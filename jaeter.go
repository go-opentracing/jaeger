package jaeger

import (
	"io"

	"github.com/opentracing/opentracing-go"
	"github.com/uber/jaeger-client-go"
	"github.com/uber/jaeger-client-go/transport"
)

type Jaeger struct {
	url         string
	serviceName string
}

type Option func(*Jaeger)

func New(url, serviceName string, opts ...Option) *Jaeger {
	j := &Jaeger{
		url:         url,
		serviceName: serviceName,
	}
	for _, opt := range opts {
		opt(j)
	}
	return j
}

func (j *Jaeger) Init() (opentracing.Tracer, io.Closer) {
	sender := transport.NewHTTPTransport(j.url)
	tracer, closer := jaeger.NewTracer(j.serviceName,
		jaeger.NewConstSampler(true),
		jaeger.NewRemoteReporter(sender, jaeger.ReporterOptions.Logger(jaeger.StdLogger)),
	)
	opentracing.SetGlobalTracer(tracer)
	return tracer, closer
}
