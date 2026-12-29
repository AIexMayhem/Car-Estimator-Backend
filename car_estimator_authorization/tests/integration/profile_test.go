//go:build integration

package integration

import (
	"context"
	"github.com/google/uuid"
	pb "github.com/nikita-itmo-gh-acc/car_estimator_api_contracts/gen/profile_v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"os"
	"strings"
	"testing"
	"time"
)

func TestProfileLifecycle(t *testing.T) {
	addr := os.Getenv("TEST_APP_ADDR")
	if addr == "" {
		t.Fatal("set TEST_APP_ADDR to a disposable auth service")
	}
	cc, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer cc.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	client := pb.NewProfileServiceClient(cc)
	id := uuid.NewString()
	user := &pb.RegisterRequest{Fullname: "Integration Test", Email: id + "@example.org", Phone: strings.ReplaceAll(id, "-", "")[:11], Password: uuid.NewString(), Birthdate: 12345678}
	if _, err := client.Register(ctx, &pb.RegisterRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Fatal(err)
	}
	reg, err := client.Register(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = client.Register(ctx, user); status.Code(err) != codes.AlreadyExists {
		t.Fatal(err)
	}
	login := &pb.LoginRequest{Email: user.Email, Password: "wrong", Source: &pb.SourceData{Ip: "127.0.0.1", UserAgent: "integration"}}
	if _, err = client.Login(ctx, login); status.Code(err) != codes.Unauthenticated {
		t.Fatal(err)
	}
	login.Password = user.Password
	session, err := client.Login(ctx, login)
	if err != nil {
		t.Fatal(err)
	}
	if session.UserId.Value != reg.UserId.Value {
		t.Fatal("wrong identity")
	}
	private := metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+session.Tokens.AccessToken)
	if _, err = client.GetUser(private, &pb.UserRequest{UserId: reg.UserId}); err != nil {
		t.Fatal(err)
	}
	refresh := metadata.AppendToOutgoingContext(ctx, "refreshtoken", session.Tokens.RefreshToken)
	tokens, err := client.Refresh(refresh, login.Source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = client.Refresh(refresh, login.Source); status.Code(err) != codes.Unauthenticated {
		t.Fatal("refresh replay", err)
	}
	cleanup := metadata.AppendToOutgoingContext(ctx, "refreshtoken", tokens.RefreshToken)
	if _, err = client.Unregister(cleanup, &emptypb.Empty{}); err != nil {
		t.Fatal(err)
	}
}
