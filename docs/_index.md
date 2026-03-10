---
title: PDF Merge Site
meta_desc: Pulumi-Paket für eine deutschsprachige PDF-Merge-Website auf AWS. Die öffentliche Produktreferenz ist pdfzus.de.
layout: package
---

# PDF Merge Site

`pdfzus-merge-site` rollt eine statische Website für lokales PDF-Zusammenführen auf AWS aus. Die Komponente kapselt S3, CloudFront und optional Route53 in einer einzigen Pulumi-Ressource.

Die öffentliche Produktseite von pdfzus bleibt:
[https://pdfzus.de/](https://pdfzus.de/)

## Warum dieses Paket?

- Datenschutzfreundlicher Browser-Workflow
- Einfache Bereitstellung als statische Website
- Pulumi-kompatible Ressource mit klaren Outputs
- Optionale eigene Domain über Route53

## Beispiel in YAML

```yaml
resources:
  site:
    type: pdfzus-merge-site:index:PdfMergeSite
    properties:
      projectTag: "bewerbung"
      priceClass: "PriceClass_100"

outputs:
  websiteUrl: ${site.websiteUrl}
```

## Was ausgerollt wird

- privates S3-Bucket für die Site-Dateien
- CloudFront-Distribution mit HTTPS
- Bucket-Policy für CloudFront Origin Access Control
- optionale DNS-Einträge in Route53
