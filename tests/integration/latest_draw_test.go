package integration_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	lotteryv1 "github.com/lihai1/stat-tree-server/pkg/gen"
)

var _ = Describe("GetLatestDraw", func() {
	It("returns the newest draw, or NotFound on an empty archive", func() {
		ctx := context.Background()
		health, err := grpcClient.HealthCheck(ctx, &lotteryv1.HealthCheckRequest{})
		Expect(err).NotTo(HaveOccurred())

		draw, err := grpcClient.GetLatestDraw(ctx, &lotteryv1.GetLatestDrawRequest{})
		if health.GetDrawsLoaded() == 0 {
			Expect(status.Code(err)).To(Equal(codes.NotFound))
			return
		}
		Expect(err).NotTo(HaveOccurred())
		Expect(draw.GetNumbers()).To(HaveLen(6))
		Expect(draw.GetDrawNumber()).To(BeNumerically(">", 0))
		Expect(draw.GetDrawDate().AsTime().Year()).To(BeNumerically(">", 2000))
	})
})
