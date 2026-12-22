package app

import (
	"context"
	"github.com/jackc/pgx/v5"
	p "github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"net/http"
	"strconv"
	"time"
)

type metrics struct {
	created, redirects, revoked, expired, errors, blocked p.Counter
	requests                                              *p.CounterVec
	seconds                                               *p.HistogramVec
}

func (m *metrics) observe(route string, status int, start time.Time) {
	m.requests.WithLabelValues(route, strconv.Itoa(status)).Inc()
	m.seconds.WithLabelValues(route).Observe(time.Since(start).Seconds())
}
func (a *App) setup() {
	reg := p.NewRegistry()
	counter := func(name string) p.Counter {
		c := p.NewCounter(p.CounterOpts{Name: "shorturl_" + name, Help: name})
		reg.MustRegister(c)
		return c
	}
	m := &metrics{counter("urls_created_total"), counter("redirects_total"), counter("urls_revoked_total"), counter("expired_access_total"), counter("db_errors_total"), counter("rate_limit_rejected_total"),
		p.NewCounterVec(p.CounterOpts{Name: "shorturl_http_requests_total", Help: "HTTP requests"}, []string{"route", "status"}),
		p.NewHistogramVec(p.HistogramOpts{Name: "shorturl_http_request_duration_seconds", Help: "HTTP seconds"}, []string{"route"})}
	a.metrics = m
	reg.MustRegister(m.requests, m.seconds, collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		p.NewGaugeFunc(p.GaugeOpts{Name: "shorturl_db_connections_in_use", Help: "Busy"}, func() float64 { return float64(a.db.Stat().AcquiredConns()) }),
		p.NewGaugeFunc(p.GaugeOpts{Name: "shorturl_db_connections_max", Help: "Capacity"}, func() float64 { return float64(a.db.Stat().MaxConns()) }), Queries)
	mux := http.NewServeMux()
	a.Monitor = mux
	mux.Handle("GET /metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if _, err := a.db.Exec(ctx, "SELECT code FROM urls,rate_limits LIMIT 0"); err != nil {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(200)
	})
}

var Queries = p.NewHistogram(p.HistogramOpts{Name: "shorturl_db_query_duration_seconds", Help: "SQL duration"})

type Tracer struct{}

func (Tracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	return context.WithValue(ctx, Tracer{}, time.Now())
}
func (Tracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	Queries.Observe(time.Since(ctx.Value(Tracer{}).(time.Time)).Seconds())
}
