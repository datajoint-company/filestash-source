package plg_backend_s3

import (
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"

	. "github.com/mickael-kerjean/filestash/server/common"
	"github.com/mickael-kerjean/filestash/server/pkg/tracer"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/request"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

func (this S3Backend) newSession() *session.Session {
	sess := session.New(this.config)
	start, finish := tracingHandlers()
	sess.Handlers.Send.PushFrontNamed(start)
	sess.Handlers.CompleteAttempt.PushBackNamed(finish)
	return sess
}

// tracingHandlers open a span when a request is sent and close it when the
// attempt completes. A session serves many requests at once (a folder delete
// runs one per worker), so each span is kept against its own request.
func tracingHandlers() (start request.NamedHandler, finish request.NamedHandler) {
	var spans sync.Map // *request.Request -> ISpan
	start = request.NamedHandler{
		Name: "filestash.tracing.start",
		Fn: func(r *request.Request) {
			opts := tracer.SpanOptions{
				Kind:    tracer.KindClient,
				Service: "S3",
				Attributes: map[string]string{
					"aws.service":   r.ClientInfo.ServiceName,
					"aws.operation": r.Operation.Name,
					"aws.region":    r.ClientInfo.SigningRegion,

					"s3.bucket":      _awsStringField(r.Params, "Bucket"),
					"s3.key":         _awsStringField(r.Params, "Key"),
					"s3.prefix":      _awsStringField(r.Params, "Prefix"),
					"s3.copy_source": _awsStringField(r.Params, "CopySource"),
				},
			}
			for k, v := range opts.Attributes {
				if v == "" {
					delete(opts.Attributes, k)
				}
			}
			spans.Store(r, tracer.StartSpan(tracer.TraceFromContext(r.Context()), r.Operation.Name, opts))
		},
	}
	finish = request.NamedHandler{
		Name: "filestash.tracing.finish",
		Fn: func(r *request.Request) {
			v, ok := spans.LoadAndDelete(r)
			if !ok {
				return
			}
			span := v.(ISpan)
			if r.Error != nil {
				span.SetError(r.Error)
			}
			span.Close()
		},
	}
	return start, finish
}

func (this S3Backend) createSession(bucket string) *session.Session {
	if this.params["region"] == "" {
		newParams := map[string]string{"bucket": bucket}
		for k, v := range this.params {
			newParams[k] = v
		}
		if c := S3Cache.Get(newParams); c == nil {
			client := s3.New(this.newSession())
			res, err := client.GetBucketLocationWithContext(this.app.Context, &s3.GetBucketLocationInput{
				Bucket: aws.String(bucket),
			})
			if err == nil && res.LocationConstraint != nil {
				this.config.Region = res.LocationConstraint
			}
			S3Cache.Set(newParams, this.config.Region)
		} else {
			this.config.Region = c.(*string)
		}
	}
	return this.newSession()
}

func _awsStringField(v interface{}, name string) string {
	rv := reflect.Indirect(reflect.ValueOf(v))
	if !rv.IsValid() {
		return ""
	}
	field := rv.FieldByName(name)
	if !field.IsValid() || field.IsNil() {
		return ""
	}
	val, ok := field.Interface().(*string)
	if !ok {
		return ""
	}
	return aws.StringValue(val)
}

type S3Path struct {
	bucket string
	path   string
}

func (s S3Backend) path(p string) S3Path {
	sp := strings.Split(p, "/")
	bucket := ""
	if len(sp) > 1 {
		bucket = sp[1]
	}
	path := ""
	if len(sp) > 2 {
		path = strings.Join(sp[2:], "/")
	}
	return S3Path{
		bucket,
		path,
	}
}

// CreateSession and Path are createSession and path for the s3_oidc backend,
// which wraps this one.
func (this S3Backend) CreateSession(bucket string) *session.Session {
	return this.createSession(bucket)
}

func (s S3Backend) Path(p string) S3Path {
	return s.path(p)
}

func (s S3Backend) metadata() map[string]*string {
	out := map[string]*string{}
	for _, kval := range strings.Split(s.params["metadata"], ",") {
		key, value, ok := strings.Cut(strings.TrimSpace(kval), "=")
		if !ok || key == "" {
			continue
		}
		out[key] = NewString(value)
	}
	return out
}

// ambientCredentials allows a session without keys to fall back on the server's
// own AWS identity (environment, instance or pod role, and role_arn assumed with
// it). Off unless FS_S3_AMBIENT_CREDENTIALS is true: otherwise anyone who can
// reach the login endpoint acts as the server.
func ambientCredentials() bool {
	on, err := strconv.ParseBool(strings.TrimSpace(os.Getenv("FS_S3_AMBIENT_CREDENTIALS")))
	return err == nil && on
}
