package member

import (
	"context"
	"fmt"
	"member/internal/repository"
	"member/structs"
)

type MemberService struct{}

func NewMemberService() *MemberService {
	return &MemberService{}
}

func (m MemberService) GetById(ctx context.Context, id int64) (*structs.UserInfo, error) {
	fmt.Print("Oh")
	return repository.GetById(ctx, id)
}
