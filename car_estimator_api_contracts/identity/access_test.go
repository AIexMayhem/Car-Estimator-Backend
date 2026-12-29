package identity

import (
	"context"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"testing"
)

func TestSubject(t *testing.T) {
	id := uuid.New()
	t.Setenv("SECRET_KEY", "short")
	if _, err := Issue(id); err == nil {
		t.Fatal("weak secret accepted")
	}
	t.Setenv("SECRET_KEY", "00000000000000000000000000000001")
	token, err := Issue(id)
	if err != nil {
		t.Fatal(err)
	}
	ctx := func(header string) context.Context {
		return metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", header))
	}
	if got, err := Subject(ctx("Bearer " + token)); err != nil || got != id.String() {
		t.Fatal(got, err)
	}
	for _, header := range []string{"", "Basic " + token, "Bearer " + token + "x"} {
		if _, err := Subject(ctx(header)); status.Code(err) != codes.Unauthenticated {
			t.Fatal("invalid header accepted")
		}
	}
	t.Setenv("SECRET_KEY", "00000000000000000000000000000002")
	if _, err := Subject(ctx("Bearer " + token)); err == nil {
		t.Fatal("wrong key accepted")
	}
}
