package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"ocula-backend/internal/dto/request"
	"ocula-backend/internal/dto/response"
	"ocula-backend/internal/entity"
	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/repository"
)

type ILearningSpaceUsecase interface {
	Create(ctx context.Context, p *response.Principal, req request.CreateLearningSpaceRequest) (*response.LearningSpaceResponse, error)
	ListMine(ctx context.Context, p *response.Principal) ([]response.LearningSpaceResponse, error)
	GetByID(ctx context.Context, p *response.Principal, spaceID uuid.UUID) (*response.LearningSpaceResponse, error)
	Update(ctx context.Context, p *response.Principal, spaceID uuid.UUID, req request.UpdateLearningSpaceRequest) (*response.LearningSpaceResponse, error)

	CreateJoinCode(ctx context.Context, p *response.Principal, spaceID uuid.UUID, req request.CreateJoinCodeRequest) (*response.JoinCodeResponse, error)
	ListJoinCodes(ctx context.Context, p *response.Principal, spaceID uuid.UUID) ([]response.JoinCodeResponse, error)
	RevokeJoinCode(ctx context.Context, p *response.Principal, spaceID, codeID uuid.UUID) error
}

type LearningSpaceUsecase struct {
	spaceRepo    repository.ILearningSpaceRepository
	joinCodeRepo repository.ISpaceJoinCodeRepository
}

func NewLearningSpaceUsecase(
	spaceRepo repository.ILearningSpaceRepository,
	joinCodeRepo repository.ISpaceJoinCodeRepository,
) ILearningSpaceUsecase {
	return &LearningSpaceUsecase{
		spaceRepo:    spaceRepo,
		joinCodeRepo: joinCodeRepo,
	}
}

var _ ILearningSpaceUsecase = (*LearningSpaceUsecase)(nil)

func (u *LearningSpaceUsecase) Create(ctx context.Context, p *response.Principal, req request.CreateLearningSpaceRequest) (*response.LearningSpaceResponse, error) {
  if p.Role != entity.RoleTeacher {
    return nil, apperr.Forbidden()
  }

  spaceName := strings.TrimSpace(req.Name)
  if spaceName == "" || len(spaceName) > 150 {
    return nil, apperr.BadRequest("nama ruang belajar tidak valid")
  }

  var desc *string
  
  if req.Description != nil {
   	trimmed := strings.TrimSpace(*req.Description)
    if trimmed != "" {
      desc = &trimmed
    }
  }

  now := time.Now().UTC()

  newSpace := &entity.LearningSpace{
    ID: uuid.New(),
    TeacherAccountID: p.UserID,
    Name: req.Name,
    Description: desc,
    Status: "ACTIVE",
    CreatedAt: now,
    UpdatedAt: now,
  }

  if err := u.spaceRepo.Create(ctx, newSpace); err != nil {
    return nil, apperr.Internal(err)
  }
  res, err := u.toLearningSpaceResponse(newSpace)
  if err != nil {
    return nil, apperr.Internal(err)
  }
  
  return &res, nil
}

func (u *LearningSpaceUsecase) ListMine(ctx context.Context, p *response.Principal) ([]response.LearningSpaceResponse, error) {
  var spaces []entity.LearningSpace
  var err error

  switch p.Role {
    case entity.RoleTeacher: 
      spaces, err = u.spaceRepo.ListByTeacherID(ctx, p.UserID)
    case entity.RoleStudent:
      spaces, err = u.spaceRepo.ListByStudentID(ctx, p.UserID)
    default:
      return nil, apperr.Forbidden()
  }

  if err != nil {
    return nil, apperr.Internal(err)
  }

  res := make([]response.LearningSpaceResponse, 0, len(spaces))
  for _, s := range spaces {
    item, err := u.toLearningSpaceResponse(&s)
    if err != nil {
      return nil, err
    }
    res = append(res, item)
  }

  return res, nil
}

func (u *LearningSpaceUsecase) toLearningSpaceResponse(ls *entity.LearningSpace) (response.LearningSpaceResponse, error) {
 	if ls == nil {
		return response.LearningSpaceResponse{}, apperr.BadRequest("learning space entity is nil")
	}


	return response.LearningSpaceResponse{
	  ID: ls.ID,
		TeacherAccountID: ls.TeacherAccountID,
		Name: ls.Name,
		Description: ls.Description,
		Status: ls.Status,
		CreatedAt: ls.CreatedAt,
		UpdatedAt: ls.UpdatedAt,
	}, nil
}
