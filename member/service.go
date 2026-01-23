package member

import (
	"context"
	"member/internal/repository"
	"member/structs"
)

func GetById(ctx context.Context, id int64) (*structs.UserInfo, error) {
	return repository.GetById(ctx, id)
}
