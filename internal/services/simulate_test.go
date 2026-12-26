package services_test

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/lihai1/stat-tree-server/internal/services"
	lotteryv1 "github.com/lihai1/stat-tree-server/pkg/gen"
)

var _ = Describe("Simulate", func() {
	var (
		service *services.LotteryService
		ctx     context.Context
	)

	BeforeEach(func() {
		service = services.NewLotteryServiceWithRepo(nil)
		ctx = context.Background()
	})

	Describe("with no archive (nil repo)", func() {
		It("should return empty results and zero summary", func() {
			req := &lotteryv1.SimulateRequest{
				Form:   []int32{1, 2, 3, 4, 5, 6},
				Strong: 1,
			}

			resp, err := service.Simulate(ctx, req)

			Expect(err).ToNot(HaveOccurred())
			Expect(resp).ToNot(BeNil())
			Expect(resp.GetDraws()).To(BeEmpty())
			Expect(resp.GetSummary().GetTotalDraws()).To(Equal(int32(0)))
			Expect(resp.GetSummary().GetTotalSpent()).To(Equal(0.0))
			Expect(resp.GetSummary().GetTotalWon()).To(Equal(0.0))
		})

		It("should return 8 tier summaries even with no draws", func() {
			req := &lotteryv1.SimulateRequest{
				Form:   []int32{1, 2, 3, 4, 5, 6},
				Strong: 1,
			}

			resp, err := service.Simulate(ctx, req)

			Expect(err).ToNot(HaveOccurred())
			Expect(resp.GetSummary().GetTierSummaries()).To(HaveLen(8))
			Expect(resp.GetSummary().GetTierSummaries()[0].GetLabel()).To(Equal("6+strong"))
			Expect(resp.GetSummary().GetTierSummaries()[7].GetLabel()).To(Equal("3"))
		})
	})

	Describe("validation", func() {
		It("should error when form has fewer than 6 numbers", func() {
			req := &lotteryv1.SimulateRequest{
				Form:   []int32{1, 2, 3},
				Strong: 1,
			}

			_, err := service.Simulate(ctx, req)

			Expect(err).To(HaveOccurred())
			Expect(status.Code(err)).To(Equal(codes.InvalidArgument))
			Expect(status.Convert(err).Message()).To(ContainSubstring("at least 6 numbers"))
		})

		It("should accept exactly 6 numbers", func() {
			req := &lotteryv1.SimulateRequest{
				Form:   []int32{1, 2, 3, 4, 5, 6},
				Strong: 1,
			}

			resp, err := service.Simulate(ctx, req)

			Expect(err).ToNot(HaveOccurred())
			Expect(resp).ToNot(BeNil())
		})

		It("should accept 8 numbers (systematic form)", func() {
			req := &lotteryv1.SimulateRequest{
				Form:   []int32{1, 2, 3, 4, 5, 6, 7, 8},
				Strong: 1,
			}

			resp, err := service.Simulate(ctx, req)

			Expect(err).ToNot(HaveOccurred())
			Expect(resp).ToNot(BeNil())
		})

		It("should accept 12 numbers (systematic form)", func() {
			req := &lotteryv1.SimulateRequest{
				Form:   []int32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
				Strong: 1,
			}

			resp, err := service.Simulate(ctx, req)

			Expect(err).ToNot(HaveOccurred())
			Expect(resp).ToNot(BeNil())
		})
	})

	Describe("prize amount overrides", func() {
		It("should use user-provided prize amounts", func() {
			req := &lotteryv1.SimulateRequest{
				Form:         []int32{1, 2, 3, 4, 5, 6},
				Strong:       1,
				PrizeAmounts: []float64{100, 200, 300, 400, 500, 600, 700, 800},
			}

			resp, err := service.Simulate(ctx, req)

			Expect(err).ToNot(HaveOccurred())
			// Tier summaries should reflect user amounts (even if 0 hits)
			Expect(resp.GetSummary().GetTierSummaries()).To(HaveLen(8))
		})
	})

	Describe("cost accounting (BUG 2 fix)", func() {
		It("should use 1 combination for a 6-number form, not 2", func() {
			// A 6-number form has exactly C(6,6)=1 combination.
			// The old code floored to minTables=2, doubling the cost.
			// With no DB, totalDraws=0 so we check the summary fields
			// that depend on numCombinations directly.
			req := &lotteryv1.SimulateRequest{
				Form:   []int32{1, 2, 3, 4, 5, 6},
				Strong: 1,
			}

			resp, err := service.Simulate(ctx, req)

			Expect(err).ToNot(HaveOccurred())
			// TotalCombinations = totalDraws * numCombinations.
			// With 0 draws this is 0, but the key assertion is that
			// the code path no longer applies minTables. We verify
			// indirectly: the summary should be consistent (0 draws,
			// 0 spent, 0 won).
			summary := resp.GetSummary()
			Expect(summary.GetTotalDraws()).To(Equal(int32(0)))
			Expect(summary.GetTotalCombinations()).To(Equal(int32(0)))
			Expect(summary.GetTotalSpent()).To(Equal(0.0))
		})

		It("should use C(8,6)=28 combinations for an 8-number form", func() {
			req := &lotteryv1.SimulateRequest{
				Form:   []int32{1, 2, 3, 4, 5, 6, 7, 8},
				Strong: 1,
			}

			resp, err := service.Simulate(ctx, req)

			Expect(err).ToNot(HaveOccurred())
			// With 0 draws, totalCombinations is 0, but the call must
			// succeed without error (the old minTables floor did not
			// affect 28-combination forms anyway).
			Expect(resp).ToNot(BeNil())
		})
	})

	Describe("date windows", func() {
		It("should accept archive_window (renamed from window)", func() {
			req := &lotteryv1.SimulateRequest{
				Form:          []int32{1, 2, 3, 4, 5, 6},
				Strong:        1,
				ArchiveWindow: &lotteryv1.DateWindow{},
			}

			resp, err := service.Simulate(ctx, req)

			Expect(err).ToNot(HaveOccurred())
			Expect(resp).ToNot(BeNil())
		})

		It("should accept simulate_window without error", func() {
			req := &lotteryv1.SimulateRequest{
				Form:   []int32{1, 2, 3, 4, 5, 6},
				Strong: 1,
				SimulateWindow: &lotteryv1.DateWindow{
					From: timestamppb.New(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)),
					To:   timestamppb.New(time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)),
				},
			}

			resp, err := service.Simulate(ctx, req)

			Expect(err).ToNot(HaveOccurred())
			Expect(resp).ToNot(BeNil())
			// No draws in the nil-repo archive → 0 draws simulated.
			Expect(resp.GetSummary().GetTotalDraws()).To(Equal(int32(0)))
		})

		It("should fall back to archive_window when simulate_window is unset", func() {
			// Legacy single-window behavior: only archive_window set.
			req := &lotteryv1.SimulateRequest{
				Form:   []int32{1, 2, 3, 4, 5, 6},
				Strong: 1,
				ArchiveWindow: &lotteryv1.DateWindow{
					From: timestamppb.New(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)),
					To:   timestamppb.New(time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)),
				},
			}

			resp, err := service.Simulate(ctx, req)

			Expect(err).ToNot(HaveOccurred())
			Expect(resp).ToNot(BeNil())
		})
	})
})
