package services

import (
	"context"
	"github.com/icecarti/feed_service/database"
	pb "github.com/nikita-itmo-gh-acc/car_estimator_api_contracts/gen/feed_v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

func TestRejectBeforeStorage(t *testing.T) {
	s := NewFeedService(nil, nil)
	ctx := context.Background()
	if _, err := s.ListListings(ctx, &pb.ListListingsRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Fatal(err)
	}
	_, a := s.CreateListing(ctx, &pb.CreateListingRequest{})
	_, b := s.UpdateListing(ctx, &pb.UpdateListingRequest{})
	_, c := s.DeleteListing(ctx, &pb.DeleteListingRequest{})
	_, d := s.AddToFavorites(ctx, &pb.AddToFavoritesRequest{})
	for _, err := range []error{a, b, c, d} {
		if status.Code(err) != codes.Unauthenticated {
			t.Fatal(err)
		}
	}
}

type pageRepo struct {
	database.ListingRepository
	sort string
}

func (p *pageRepo) List(ctx context.Context, page, size int, sort string) ([]database.Listing, error) {
	p.sort = sort
	return []database.Listing{{ListingID: "last"}}, nil
}
func (p *pageRepo) Count(ctx context.Context, query *string) (int32, error) { return 21, nil }
func TestFinalPage(t *testing.T) {
	repo := new(pageRepo)
	s := NewFeedService(repo, nil)
	result, err := s.ListListings(context.Background(), &pb.ListListingsRequest{Page: &pb.PageRequest{PageNumber: 3, PageSize: 10}, SortBy: pb.SortBy_SORT_PRICE_ASC})
	if err != nil {
		t.Fatal(err)
	}
	if repo.sort != "price_asc" || result.PageMetadata.TotalItems != 21 || result.PageMetadata.TotalPages != 3 || result.PageMetadata.CurrentPage != 3 || len(result.Listings) != 1 {
		t.Fatal(result, repo.sort)
	}
}
