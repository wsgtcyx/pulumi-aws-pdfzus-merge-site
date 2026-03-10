---
title: PDF Merge Site Installation & Configuration
meta_desc: Installation und Konfiguration des Pulumi-Pakets pdfzus-merge-site.
---

# PDF Merge Site Installation & Configuration

## Paket hinzufügen

Aus einem Release oder Git-Tag:

```bash
pulumi package add github.com/wsgtcyx/pulumi-aws-pdfzus-merge-site@v0.1.0
pulumi install
```

Lokal aus dem Quellcode:

```bash
make provider
pulumi package add ./bin/pulumi-resource-pdfzus-merge-site
pulumi install
```

## Eingaben

- `siteName`: optionales Bucket-Präfix und Anzeigename
- `projectTag`: optionaler Tag für Projekt-Zuordnung
- `tags`: zusätzliche AWS-Tags
- `priceClass`: CloudFront-Preisprofil
- `indexDocument`: Startdokument im eingebetteten Web-Build
- `errorDocument`: Fehlerdokument im eingebetteten Web-Build
- `customDomain`: optionale Domain
- `certificateArn`: ACM-Zertifikat für `customDomain`
- `hostedZoneId`: Route53-Zone für `customDomain`

## Ausgaben

- `bucketName`
- `distributionId`
- `distributionDomainName`
- `websiteUrl`

## Voraussetzungen für eigene Domain

Wenn `customDomain` gesetzt wird, müssen auch `certificateArn` und `hostedZoneId` gesetzt sein. Das ACM-Zertifikat sollte in `us-east-1` liegen, weil CloudFront dies voraussetzt.

## Produktverweis

Die öffentliche Produktseite mit Kontext, UX und deutscher Positionierung bleibt:
[https://pdfzus.de/](https://pdfzus.de/)
