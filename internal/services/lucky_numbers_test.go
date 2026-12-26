package services_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/lihai1/stat-tree-server/internal/services"
	lotteryv1 "github.com/lihai1/stat-tree-server/pkg/gen"
)

var _ = Describe("GenerateForm with lucky numbers", func() {
	service := services.NewLotteryServiceWithRepo(nil)
	numbers := []int32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}

	It("rejects more lucky numbers than the form holds, for every form type", func() {
		for formType := int32(6); formType <= 12; formType++ {
			resp, err := service.GenerateForm(context.Background(), &lotteryv1.GenerateFormRequest{
				HowMany: 2, FormType: formType, WillBe: numbers[:formType+1],
			})
			Expect(status.Code(err)).To(Equal(codes.InvalidArgument), "form type %d", formType)
			Expect(resp).To(BeNil())
		}
	})

	It("accepts exactly as many as the form holds, counting a repeated number once", func() {
		for _, willBe := range [][]int32{numbers[:6], {1, 1, 2, 3, 4, 5, 6}} {
			_, err := service.GenerateForm(context.Background(), &lotteryv1.GenerateFormRequest{
				HowMany: 2, FormType: 6, WillBe: willBe,
			})
			Expect(err).ToNot(HaveOccurred())
		}
	})
})

var _ = Describe("GetLatestDraw", func() {
	It("returns NotFound when there are no draws", func() {
		resp, err := services.NewLotteryServiceWithRepo(nil).GetLatestDraw(context.Background(), &lotteryv1.GetLatestDrawRequest{})
		Expect(status.Code(err)).To(Equal(codes.NotFound))
		Expect(resp).To(BeNil())
	})
})
