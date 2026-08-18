package rpc

import (
	"context"
	"net"
	"testing"

	incidentv1 "github.com/riskmesh/riskmesh/gen/incident/v1"
	"github.com/riskmesh/riskmesh/internal/domain"
	"github.com/riskmesh/riskmesh/internal/service/incident"
	"github.com/riskmesh/riskmesh/internal/service/incident/store"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func TestIncidentGRPCClientAndServerLifecycle(t *testing.T) {
	service := incident.NewService(store.NewMemoryIncidentRepository(), bus.NoopPublisher{})
	grpcServer := grpc.NewServer()
	incidentv1.RegisterIncidentServiceServer(grpcServer, NewIncidentServer(service))
	listener := bufconn.Listen(1024 * 1024)
	go func() { _ = grpcServer.Serve(listener) }()
	defer grpcServer.Stop()
	connection, err := grpc.NewClient("passthrough:///incident-bufnet", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatalf("dial bufconn: %v", err)
	}
	defer connection.Close()
	client := &IncidentClient{conn: connection, client: incidentv1.NewIncidentServiceClient(connection)}

	created, err := client.Create(t.Context(), domain.CreateIncidentInput{Type: "TEST", Severity: domain.SeverityP2, Title: "RPC incident", Description: "created through client", Scope: domain.Scope{Venues: []string{"venue-a"}, Portfolios: []string{"portfolio-a"}}})
	if err != nil || created.IncidentID == "" || created.Scope.Venues[0] != "venue-a" || created.Scope.Portfolios[0] != "portfolio-a" {
		t.Fatalf("created=%+v err=%v", created, err)
	}
	got, err := client.Get(t.Context(), created.IncidentID)
	if err != nil || got.Title != "RPC incident" {
		t.Fatalf("get=%+v err=%v", got, err)
	}
	items, err := client.List(t.Context(), domain.IncidentTriggered)
	if err != nil || len(items) != 1 || items[0].IncidentID != created.IncidentID {
		t.Fatalf("list=%+v err=%v", items, err)
	}
	triggered, err := client.Trigger(t.Context(), domain.TriggerIncidentInput{
		Source: "risk-service", TraceID: "trace-rpc", Type: "RISK_SIGNAL_CORRELATED",
		Severity: domain.SeverityP1, Title: "RPC triggered incident", RelatedSignalIDs: []string{"SIG-RPC"},
		CorrelationFingerprint: "rpc|fingerprint",
	})
	if err != nil || triggered.Source != "risk-service" || triggered.RelatedSignalIDs[0] != "SIG-RPC" {
		t.Fatalf("triggered=%+v err=%v", triggered, err)
	}
	acknowledged, err := client.Acknowledge(t.Context(), domain.AcknowledgeInput{IncidentID: created.IncidentID, UserID: "operator", Channel: "RPC"})
	if err != nil || acknowledged.Status != domain.IncidentAcknowledged || acknowledged.Version != 2 {
		t.Fatalf("acknowledged=%+v err=%v", acknowledged, err)
	}
	_, err = client.Get(t.Context(), "missing")
	if status.Code(err) != codes.NotFound {
		t.Fatalf("missing incident code=%v err=%v", status.Code(err), err)
	}
	if fromProtoIncident(nil).IncidentID != "" {
		t.Fatal("nil protobuf incident should map to zero value")
	}
}
