package provider

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/cloudfront"
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/route53"
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/s3"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

const (
	cloudFrontHostedZoneID = "Z2FDTNDATAQYW2"
	cachingOptimizedPolicy = "658327ea-f89d-4fab-a63d-7e88639e58f6"
)

var invalidBucketChars = regexp.MustCompile(`[^a-z0-9-]+`)

type PdfMergeSite struct {
	pulumi.ResourceState
	PdfMergeSiteArgs

	BucketName             pulumi.StringOutput `pulumi:"bucketName"`
	DistributionId         pulumi.StringOutput `pulumi:"distributionId"`
	DistributionDomainName pulumi.StringOutput `pulumi:"distributionDomainName"`
	WebsiteUrl             pulumi.StringOutput `pulumi:"websiteUrl"`
}

type PdfMergeSiteArgs struct {
	SiteName       *string           `pulumi:"siteName,optional"`
	ProjectTag     *string           `pulumi:"projectTag,optional"`
	Tags           map[string]string `pulumi:"tags,optional"`
	PriceClass     *string           `pulumi:"priceClass,optional"`
	IndexDocument  *string           `pulumi:"indexDocument,optional"`
	ErrorDocument  *string           `pulumi:"errorDocument,optional"`
	CustomDomain   *string           `pulumi:"customDomain,optional"`
	CertificateArn *string           `pulumi:"certificateArn,optional"`
	HostedZoneId   *string           `pulumi:"hostedZoneId,optional"`
}

func (site *PdfMergeSite) Annotate(a infer.Annotator) {
	a.SetToken("index", "PdfMergeSite")
	a.Describe(site, "Deployt eine deutschsprachige PDF-Merge-Website auf AWS. Die öffentliche Produktreferenz ist https://pdfzus.de/.")
	a.Describe(&site.BucketName, "Der Name des erzeugten S3-Buckets.")
	a.Describe(&site.DistributionId, "Die CloudFront-Distribution-ID.")
	a.Describe(&site.DistributionDomainName, "Der von CloudFront vergebene Hostname.")
	a.Describe(&site.WebsiteUrl, "Die öffentliche HTTPS-URL der ausgerollten Website.")
}

func (args *PdfMergeSiteArgs) Annotate(a infer.Annotator) {
	a.Describe(&args.SiteName, "Optionaler Anzeigename und Bucket-Präfix für die Website. Wenn leer, wird der Ressourcenname verwendet.")
	a.Describe(&args.ProjectTag, "Optionaler Projekt-Tag, der zusätzlich auf die AWS-Ressourcen geschrieben wird.")
	a.Describe(&args.Tags, "Zusätzliche AWS-Tags für Bucket, Distribution und DNS-Ressourcen.")
	a.Describe(&args.PriceClass, "CloudFront-Price-Class, z. B. PriceClass_100 oder PriceClass_All.")
	a.Describe(&args.IndexDocument, "Die Startdatei innerhalb des eingebetteten Web-Builds.")
	a.Describe(&args.ErrorDocument, "Die Fehlerdatei für 403/404-Antworten über CloudFront.")
	a.Describe(&args.CustomDomain, "Optionale eigene Domain für die Website, z. B. merge.example.de.")
	a.Describe(&args.CertificateArn, "ACM-Zertifikat in us-east-1 für die optionale eigene Domain.")
	a.Describe(&args.HostedZoneId, "Route53 Hosted Zone ID für die optionale eigene Domain.")
	a.SetDefault(&args.PriceClass, "PriceClass_100")
	a.SetDefault(&args.IndexDocument, "index.html")
	a.SetDefault(&args.ErrorDocument, "index.html")
}

func NewPdfMergeSite(
	ctx *pulumi.Context,
	name string,
	args PdfMergeSiteArgs,
	opts ...pulumi.ResourceOption,
) (*PdfMergeSite, error) {
	component := &PdfMergeSite{
		PdfMergeSiteArgs: args,
	}
	if err := ctx.RegisterComponentResource(Name+":index:PdfMergeSite", name, component, opts...); err != nil {
		return nil, err
	}

	if err := validateSiteArgs(args); err != nil {
		return nil, err
	}

	siteName := stringOrDefault(args.SiteName, name)
	indexDocument := stringOrDefault(args.IndexDocument, "index.html")
	errorDocument := stringOrDefault(args.ErrorDocument, "index.html")
	priceClass := stringOrDefault(args.PriceClass, "PriceClass_100")
	customErrorResponseCode := 404
	if errorDocument == indexDocument {
		customErrorResponseCode = 200
	}
	objects, err := loadSiteObjects()
	if err != nil {
		return nil, err
	}
	if !hasSiteObject(objects, indexDocument) {
		return nil, fmt.Errorf("index document %q not found in embedded web build", indexDocument)
	}
	if !hasSiteObject(objects, errorDocument) {
		return nil, fmt.Errorf("error document %q not found in embedded web build", errorDocument)
	}

	mergedTags := mergeTags(args.Tags, args.ProjectTag)
	bucketPrefix := sanitizeBucketPrefix(siteName)

	bucket, err := s3.NewBucket(ctx, name+"-bucket", &s3.BucketArgs{
		BucketPrefix: pulumi.String(bucketPrefix + "-"),
		Tags:         pulumi.ToStringMap(mergedTags),
	}, pulumi.Parent(component))
	if err != nil {
		return nil, err
	}

	_, err = s3.NewBucketPublicAccessBlock(ctx, name+"-public-access", &s3.BucketPublicAccessBlockArgs{
		Bucket:                bucket.ID(),
		BlockPublicAcls:       pulumi.Bool(true),
		BlockPublicPolicy:     pulumi.Bool(true),
		IgnorePublicAcls:      pulumi.Bool(true),
		RestrictPublicBuckets: pulumi.Bool(true),
	}, pulumi.Parent(component))
	if err != nil {
		return nil, err
	}

	for _, object := range objects {
		resourceName := safeResourceName(name + "-" + object.Key)
		_, err = s3.NewBucketObject(ctx, resourceName, &s3.BucketObjectArgs{
			Bucket:       bucket.ID(),
			Key:          pulumi.String(object.Key),
			Source:       pulumi.NewStringAsset(object.Content),
			ContentType:  pulumi.String(object.ContentType),
			CacheControl: pulumi.String(object.CacheControl),
		}, pulumi.Parent(component))
		if err != nil {
			return nil, err
		}
	}

	originAccessControl, err := cloudfront.NewOriginAccessControl(ctx, name+"-oac", &cloudfront.OriginAccessControlArgs{
		Description:                   pulumi.String("Origin access control for " + siteName),
		Name:                          pulumi.String(siteName + "-oac"),
		OriginAccessControlOriginType: pulumi.String("s3"),
		SigningBehavior:               pulumi.String("always"),
		SigningProtocol:               pulumi.String("sigv4"),
	}, pulumi.Parent(component))
	if err != nil {
		return nil, err
	}

	viewerCertificate, aliases := viewerCertificateArgs(args)
	distribution, err := cloudfront.NewDistribution(ctx, name+"-cdn", &cloudfront.DistributionArgs{
		Enabled:           pulumi.Bool(true),
		IsIpv6Enabled:     pulumi.Bool(true),
		DefaultRootObject: pulumi.String(indexDocument),
		PriceClass:        pulumi.String(priceClass),
		Aliases:           aliases,
		Origins: cloudfront.DistributionOriginArray{
			&cloudfront.DistributionOriginArgs{
				DomainName:            bucket.BucketRegionalDomainName,
				OriginId:              pulumi.String(name + "-s3-origin"),
				OriginAccessControlId: originAccessControl.ID(),
				S3OriginConfig: &cloudfront.DistributionOriginS3OriginConfigArgs{
					OriginAccessIdentity: pulumi.String(""),
				},
			},
		},
		DefaultCacheBehavior: &cloudfront.DistributionDefaultCacheBehaviorArgs{
			AllowedMethods: pulumi.StringArray{
				pulumi.String("GET"),
				pulumi.String("HEAD"),
				pulumi.String("OPTIONS"),
			},
			CachedMethods: pulumi.StringArray{
				pulumi.String("GET"),
				pulumi.String("HEAD"),
			},
			CachePolicyId:        pulumi.String(cachingOptimizedPolicy),
			Compress:             pulumi.Bool(true),
			TargetOriginId:       pulumi.String(name + "-s3-origin"),
			ViewerProtocolPolicy: pulumi.String("redirect-to-https"),
		},
		CustomErrorResponses: cloudfront.DistributionCustomErrorResponseArray{
			&cloudfront.DistributionCustomErrorResponseArgs{
				ErrorCode:          pulumi.Int(403),
				ResponseCode:       pulumi.Int(customErrorResponseCode),
				ResponsePagePath:   pulumi.String("/" + errorDocument),
				ErrorCachingMinTtl: pulumi.Int(0),
			},
			&cloudfront.DistributionCustomErrorResponseArgs{
				ErrorCode:          pulumi.Int(404),
				ResponseCode:       pulumi.Int(customErrorResponseCode),
				ResponsePagePath:   pulumi.String("/" + errorDocument),
				ErrorCachingMinTtl: pulumi.Int(0),
			},
		},
		Restrictions: &cloudfront.DistributionRestrictionsArgs{
			GeoRestriction: &cloudfront.DistributionRestrictionsGeoRestrictionArgs{
				RestrictionType: pulumi.String("none"),
			},
		},
		ViewerCertificate: viewerCertificate,
		Tags:              pulumi.ToStringMap(mergedTags),
	}, pulumi.Parent(component))
	if err != nil {
		return nil, err
	}

	policyJSON := pulumi.All(bucket.Arn, distribution.Arn).ApplyT(func(values []interface{}) (string, error) {
		bucketArn := values[0].(string)
		distributionArn := values[1].(string)

		policy := map[string]interface{}{
			"Version": "2012-10-17",
			"Statement": []map[string]interface{}{
				{
					"Sid":    "AllowCloudFrontServicePrincipalReadOnly",
					"Effect": "Allow",
					"Principal": map[string]string{
						"Service": "cloudfront.amazonaws.com",
					},
					"Action":   "s3:GetObject",
					"Resource": bucketArn + "/*",
					"Condition": map[string]map[string]string{
						"StringEquals": {
							"AWS:SourceArn": distributionArn,
						},
					},
				},
			},
		}

		encoded, err := json.Marshal(policy)
		if err != nil {
			return "", err
		}
		return string(encoded), nil
	}).(pulumi.StringOutput)

	_, err = s3.NewBucketPolicy(ctx, name+"-bucket-policy", &s3.BucketPolicyArgs{
		Bucket: bucket.ID(),
		Policy: policyJSON,
	}, pulumi.Parent(component))
	if err != nil {
		return nil, err
	}

	if args.CustomDomain != nil && strings.TrimSpace(*args.CustomDomain) != "" {
		_, err = route53.NewRecord(ctx, name+"-dns-a", &route53.RecordArgs{
			Name:   pulumi.String(*args.CustomDomain),
			Type:   pulumi.String("A"),
			ZoneId: pulumi.String(*args.HostedZoneId),
			Aliases: route53.RecordAliasArray{
				&route53.RecordAliasArgs{
					EvaluateTargetHealth: pulumi.Bool(false),
					Name:                 distribution.DomainName,
					ZoneId:               pulumi.String(cloudFrontHostedZoneID),
				},
			},
		}, pulumi.Parent(component))
		if err != nil {
			return nil, err
		}

		_, err = route53.NewRecord(ctx, name+"-dns-aaaa", &route53.RecordArgs{
			Name:   pulumi.String(*args.CustomDomain),
			Type:   pulumi.String("AAAA"),
			ZoneId: pulumi.String(*args.HostedZoneId),
			Aliases: route53.RecordAliasArray{
				&route53.RecordAliasArgs{
					EvaluateTargetHealth: pulumi.Bool(false),
					Name:                 distribution.DomainName,
					ZoneId:               pulumi.String(cloudFrontHostedZoneID),
				},
			},
		}, pulumi.Parent(component))
		if err != nil {
			return nil, err
		}
	}

	component.BucketName = bucket.Bucket
	component.DistributionId = distribution.ID().ToStringOutput()
	component.DistributionDomainName = distribution.DomainName
	component.WebsiteUrl = distribution.DomainName.ApplyT(func(domain string) string {
		if args.CustomDomain != nil && strings.TrimSpace(*args.CustomDomain) != "" {
			return "https://" + *args.CustomDomain
		}
		return "https://" + domain
	}).(pulumi.StringOutput)

	return component, nil
}

func validateSiteArgs(args PdfMergeSiteArgs) error {
	customDomain := strings.TrimSpace(stringOrDefault(args.CustomDomain, ""))
	certificateArn := strings.TrimSpace(stringOrDefault(args.CertificateArn, ""))
	hostedZoneID := strings.TrimSpace(stringOrDefault(args.HostedZoneId, ""))

	if customDomain == "" && (certificateArn != "" || hostedZoneID != "") {
		return fmt.Errorf("customDomain is required when certificateArn or hostedZoneId is provided")
	}
	if customDomain != "" && (certificateArn == "" || hostedZoneID == "") {
		return fmt.Errorf("certificateArn and hostedZoneId are required when customDomain is set")
	}

	priceClass := stringOrDefault(args.PriceClass, "PriceClass_100")
	switch priceClass {
	case "PriceClass_100", "PriceClass_200", "PriceClass_All":
		return nil
	default:
		return fmt.Errorf("unsupported priceClass %q", priceClass)
	}
}

func mergeTags(input map[string]string, projectTag *string) map[string]string {
	merged := map[string]string{
		"ManagedBy": "Pulumi",
		"Publisher": "pdfzus",
		"Service":   "pdfzus-merge-site",
	}
	for key, value := range input {
		merged[key] = value
	}
	if projectTag != nil && strings.TrimSpace(*projectTag) != "" {
		merged["Project"] = strings.TrimSpace(*projectTag)
	}
	return merged
}

func viewerCertificateArgs(args PdfMergeSiteArgs) (*cloudfront.DistributionViewerCertificateArgs, pulumi.StringArray) {
	if args.CustomDomain == nil || strings.TrimSpace(*args.CustomDomain) == "" {
		return &cloudfront.DistributionViewerCertificateArgs{
			CloudfrontDefaultCertificate: pulumi.Bool(true),
		}, nil
	}

	return &cloudfront.DistributionViewerCertificateArgs{
		AcmCertificateArn:      pulumi.String(*args.CertificateArn),
		SslSupportMethod:       pulumi.String("sni-only"),
		MinimumProtocolVersion: pulumi.String("TLSv1.2_2021"),
	}, pulumi.StringArray{pulumi.String(*args.CustomDomain)}
}

func sanitizeBucketPrefix(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	normalized = invalidBucketChars.ReplaceAllString(normalized, "-")
	normalized = strings.Trim(normalized, "-")
	if normalized == "" {
		return "pdfzus-merge-site"
	}
	if len(normalized) > 37 {
		return normalized[:37]
	}
	return normalized
}

func safeResourceName(value string) string {
	replacer := strings.NewReplacer("/", "-", ".", "-", "_", "-", " ", "-")
	name := strings.ToLower(replacer.Replace(value))
	name = invalidBucketChars.ReplaceAllString(name, "-")
	return strings.Trim(name, "-")
}

func stringOrDefault(value *string, defaultValue string) string {
	if value == nil {
		return defaultValue
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return defaultValue
	}
	return trimmed
}
