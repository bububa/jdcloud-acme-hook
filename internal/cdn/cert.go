package cdn

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jdcloud-api/jdcloud-sdk-go/core"
	"github.com/jdcloud-api/jdcloud-sdk-go/services/cdn/apis"
	"github.com/jdcloud-api/jdcloud-sdk-go/services/cdn/client"

	"github.com/bububa/jdcloud-acme-hook/config"
	"github.com/bububa/jdcloud-acme-hook/internal/model"
)

func Certificate(ctx context.Context, cfg *config.JDCloudConfig, cert *model.Cert) error {
	cred := core.NewCredentials(cfg.AK, cfg.SK)
	clt := client.NewCdnClient(cred)
	var certID string
	uploadReq := new(apis.UploadCertRequest)
	uploadReq.SetCertName(cert.Name)
	uploadReq.SetKeyFile(string(cert.Key))
	uploadReq.SetCertFile(string(cert.FullChain))
	if uploadResp, err := clt.UploadCert(uploadReq); err != nil {
		return fmt.Errorf("upload CDN cert file failed, %w", err)
	} else {
		certID = uploadResp.Result.CertId
	}
	var (
		pageNumber int = 1
		pageSize   int = 50
	)
	listReq := new(apis.GetDomainListByFilterRequest)
	listReq.SetStatus("online")
	listReq.SetKeyWord(cert.Domain)
	listReq.SetPageSize(pageSize)
	for {
		listReq.SetPageNumber(pageNumber)
		listResp, err := clt.GetDomainListByFilter(listReq)
		if err != nil {
			return fmt.Errorf("get CDN domain list failed, %w", err)
		}
		if len(listResp.Result.Domains) == 0 {
			break
		}
		for _, domain := range listResp.Result.Domains {
			if !strings.HasSuffix(domain.Domain, cert.Domain) {
				continue
			}
			certReq := new(apis.SetHttpTypeRequest)
			certReq.SetSslCertId(certID)
			certReq.SetCertFrom("ssl")
			certReq.SetHttpType("https")
			certReq.SetJumpType("https")
			certReq.SetCertName(cert.Name)
			if _, err := clt.SetHttpType(certReq); err != nil {
				slog.ErrorContext(ctx, "update CDN domain certification failed", "domain", domain.Domain, "cert_id", certID, "error", err)
				return fmt.Errorf("update CDN domain:%s certification failed, %w", domain.Domain, err)
			}
		}
		if listResp.Result.TotalCount <= pageNumber*pageSize {
			break
		}
	}
	return nil
}
