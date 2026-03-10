import pulumi
import wsgtcyx_pdfzus_merge_site as pdfzus_merge_site

site = pdfzus_merge_site.PdfMergeSite(
    "bewerbung",
    project_tag="bewerbung",
    site_name="bewerbung-pdf-merge",
    price_class="PriceClass_100",
    tags={
        "environment": "demo",
        "source": "pulumi",
    },
)

pulumi.export("websiteUrl", site.website_url)
pulumi.export("distributionDomainName", site.distribution_domain_name)
