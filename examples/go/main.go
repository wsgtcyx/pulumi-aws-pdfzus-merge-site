package main

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	pdfzusmergesite "github.com/wsgtcyx/pulumi-aws-pdfzus-merge-site/sdk/go/pdfzusmergesite"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		site, err := pdfzusmergesite.NewPdfMergeSite(ctx, "bewerbung", &pdfzusmergesite.PdfMergeSiteArgs{
			ProjectTag: pulumi.String("bewerbung"),
			SiteName:   pulumi.String("bewerbung-pdf-merge"),
			PriceClass: pulumi.String("PriceClass_100"),
			Tags: pulumi.StringMap{
				"environment": pulumi.String("demo"),
				"source":      pulumi.String("pulumi"),
			},
		})
		if err != nil {
			return err
		}
		ctx.Export("websiteUrl", site.WebsiteUrl)
		ctx.Export("distributionDomainName", site.DistributionDomainName)
		return nil
	})
}
