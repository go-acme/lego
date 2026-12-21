package tencentcloud

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-acme/lego/v5/challenge/dns01"
	dnspod "github.com/go-acme/tencentclouddnspod/v20210323"
	errorsdk "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	"golang.org/x/net/idna"
)

func (d *DNSProvider) getHostedZone(ctx context.Context, domain string) (*dnspod.DomainListItem, error) {
	request := dnspod.NewDescribeDomainListRequest()

	var domains []*dnspod.DomainListItem

	for {
		response, err := dnspod.DescribeDomainListWithContext(ctx, d.client, request)
		if err != nil {
			return nil, fmt.Errorf("API call failed: %w", err)
		}

		domains = append(domains, response.Response.DomainList...)

		if uint64(len(domains)) >= *response.Response.DomainCountInfo.AllTotal {
			break
		}

		request.Offset = new(int64(len(domains)))
	}

	authZone, err := dns01.DefaultClient().FindZoneByFqdn(ctx, domain)
	if err != nil {
		return nil, fmt.Errorf("could not find zone: %w", err)
	}

	var hostedZone *dnspod.DomainListItem

	for _, zone := range domains {
		unfqdn := dns01.UnFqdn(authZone)
		if *zone.Name == unfqdn || *zone.Punycode == unfqdn {
			hostedZone = zone
		}
	}

	if hostedZone == nil {
		return nil, fmt.Errorf("zone %s not found in dnspod for domain %s", authZone, domain)
	}

	return hostedZone, nil
}

func (d *DNSProvider) findTxtRecords(ctx context.Context, zone *dnspod.DomainListItem, info dns01.ChallengeInfo) ([]*dnspod.RecordListItem, error) {
	recordName, err := extractRecordName(info, *zone.Name)
	if err != nil {
		return nil, err
	}

	request := dnspod.NewDescribeRecordListRequest()
	request.Domain = zone.Name
	request.DomainId = zone.DomainId
	request.Subdomain = new(recordName)
	request.RecordType = new("TXT")
	request.RecordLine = new("默认")

	response, err := dnspod.DescribeRecordListWithContext(ctx, d.client, request)
	if err != nil {
		if sdkError, ok := errors.AsType[*errorsdk.TencentCloudSDKError](err); ok {
			if sdkError.Code == dnspod.RESOURCENOTFOUND_NODATAOFRECORD {
				return nil, nil
			}
		}

		return nil, err
	}

	return response.Response.RecordList, nil
}

func extractRecordName(info dns01.ChallengeInfo, zone string) (string, error) {
	asciiDomain, err := idna.ToASCII(zone)
	if err != nil {
		return "", fmt.Errorf("fail to convert punycode: %w", err)
	}

	subDomain, err := dns01.ExtractSubDomainInfo(info, asciiDomain, "@")
	if err != nil {
		return "", err
	}

	return subDomain, nil
}
