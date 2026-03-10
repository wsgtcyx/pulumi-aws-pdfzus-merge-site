import * as pdfzusMergeSite from "@wsgtcyx/pdfzus-merge-site";

const site = new pdfzusMergeSite.PdfMergeSite("bewerbung", {
  projectTag: "bewerbung",
  siteName: "bewerbung-pdf-merge",
  priceClass: "PriceClass_100",
  tags: {
    environment: "demo",
    source: "pulumi",
  },
});

export const websiteUrl = site.websiteUrl;
export const distributionDomainName = site.distributionDomainName;
