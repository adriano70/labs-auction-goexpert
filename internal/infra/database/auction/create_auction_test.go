package auction

import (
	"context"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestCreateAuctionClosesAuctionAfterConfiguredDuration(t *testing.T) {
	t.Setenv("AUCTION_DURATION", "20ms")
	t.Setenv("AUCTION_INTERVAL", "1h")

	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("closes an active auction in background", func(mt *mtest.T) {
		mt.AddMockResponses(
			mtest.CreateSuccessResponse(),
			mtest.CreateSuccessResponse(
				bson.E{Key: "n", Value: 1},
				bson.E{Key: "nModified", Value: 1},
			),
			mtest.CreateCursorResponse(
				0,
				mt.Coll.Database().Name()+"."+mt.Coll.Name(),
				mtest.FirstBatch,
				bson.D{
					{Key: "_id", Value: "auction-1"},
					{Key: "product_name", Value: "Notebook"},
					{Key: "category", Value: "Electronics"},
					{Key: "description", Value: "A notebook in excellent condition"},
					{Key: "condition", Value: auction_entity.Used},
					{Key: "status", Value: auction_entity.Completed},
					{Key: "timestamp", Value: time.Now().Unix()},
				},
			),
		)

		repository := &AuctionRepository{
			Collection:      mt.Coll,
			auctionDuration: GetAuctionDuration(),
		}
		createdAt := time.Now()
		auction := &auction_entity.Auction{
			Id:          "auction-1",
			ProductName: "Notebook",
			Category:    "Electronics",
			Description: "A notebook in excellent condition",
			Condition:   auction_entity.Used,
			Status:      auction_entity.Active,
			Timestamp:   createdAt,
		}

		if err := repository.CreateAuction(context.Background(), auction); err != nil {
			t.Fatalf("CreateAuction() error = %v", err)
		}
		if auction.Status != auction_entity.Active {
			t.Fatalf("status immediately after creation = %v, want Active", auction.Status)
		}

		time.Sleep(5 * GetAuctionDuration())

		closedAuction, err := repository.FindAuctionById(context.Background(), auction.Id)
		if err != nil {
			t.Fatalf("FindAuctionById() error = %v", err)
		}
		if closedAuction.Status != auction_entity.Completed {
			t.Fatalf("status after auction duration = %v, want Completed", closedAuction.Status)
		}
	})
}
