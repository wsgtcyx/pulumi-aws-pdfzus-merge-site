# pulumi-aws-pdfzus-merge-site

`pulumi-aws-pdfzus-merge-site` ist ein öffentliches Pulumi-Komponentenpaket für AWS. Es stellt die Ressource `PdfMergeSite` bereit, die eine eigenständige Website zum lokalen Zusammenführen von PDFs auf S3 und CloudFront ausrollt.

Die öffentliche Produktseite von pdfzus finden Sie hier:
[https://pdfzus.de/](https://pdfzus.de/)

## Was dieses Paket bereitstellt

- Ein privates S3-Bucket für die statischen Dateien
- CloudFront als HTTPS-Frontend
- Optional ein eigenes Domain-Mapping über Route53
- Eine sofort nutzbare, deutschsprachige PDF-Merge-Oberfläche
- Lokale PDF-Verarbeitung im Browser ohne Upload der Dokumente

## Ressource

### `pdfzus-merge-site:index:PdfMergeSite`

Verfügbare Eingaben:

- `siteName`
- `projectTag`
- `tags`
- `priceClass`
- `indexDocument`
- `errorDocument`
- `customDomain`
- `certificateArn`
- `hostedZoneId`

Wichtige Ausgaben:

- `bucketName`
- `distributionId`
- `distributionDomainName`
- `websiteUrl`

## Lokale Entwicklung

Voraussetzungen:

- Go
- Node.js + pnpm
- `pulumi` CLI
- `pulumictl`

Beispiel:

```bash
make build
make codegen
make test
```

## Paket lokal verwenden

```bash
make provider
pulumi package add ./bin/pulumi-resource-pdfzus-merge-site
pulumi install
```

Danach kann die Ressource `pdfzus-merge-site:index:PdfMergeSite` in einem Pulumi-Projekt verwendet werden.

## Geplante Veröffentlichungsform

Das Paket ist als GitHub-Release-basiertes Pulumi-Paket ausgelegt. Das Plugin wird aus Releases geladen; die Registry-Dokumentation wird über das Pulumi-Registry-Repository eingebunden.

## Build-Notizen

- Der Web-Client lebt unter `web/`
- Das Build landet zuerst unter `web/dist`
- `make build_web` kopiert die Dateien nach `provider/site/dist`
- Diese Dateien werden per `go:embed` in das Provider-Binary eingebettet
