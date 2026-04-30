package utils

import (
	"context"
	"fmt"

	"mall-tenant/backend/internal/model"
)

const (
	TenantIdPrefix = "MT"
	TenantIdLength = 10
)

func GenerateTenantId(ctx context.Context, seqModel model.TenantIdSequenceModel) (string, error) {
	sequence, err := seqModel.NextSequence(ctx, TenantIdPrefix)
	if err != nil {
		return "", err
	}

	tenantId := fmt.Sprintf("%s%08d", TenantIdPrefix, sequence)
	return tenantId, nil
}
