package services

import (
	"context"
	"suplier/configs"
	"suplier/dto"
	"suplier/entities"
	"suplier/enums"
	"suplier/module/repositories"
	"suplier/utils"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	DB       *gorm.DB
	Config   *configs.EnvConfig
	Log      *zerolog.Logger
	UserRepo repositories.UserRepository
}

func NewUserService(ctx context.Context, db *gorm.DB) *UserService {

	return &UserService{
		DB:       db,
		UserRepo: repositories.NewUserRepository(db),
		Config:   ctx.Value(enums.ConfigCtxKey).(*configs.EnvConfig),
		Log:      ctx.Value(enums.LoggerCtxKey).(*zerolog.Logger),
	}
}

func (s UserService) Authentication(input dto.LoginRequest) (*dto.UserResponse, *utils.JWTToken, *utils.APIStatus) {

	user, err := s.UserRepo.Authentication(input.Username)
	if err != nil {
		return nil, nil, enums.StatusUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(input.Password),
	); err != nil {
		return nil, nil, enums.StatusUnauthorized
	}

	claims := &utils.JWTClaims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(
				time.Now().Add(s.Config.JWTDureation),
			),
		},
	}

	token, err := configs.MarshalClaims(s.Config.JWTSecret, claims)
	if err != nil {
		return nil, nil, enums.StatusInternalServerError
	}

	return &dto.UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Role:     user.Role,
		Token:    token.GetBearer(),
	}, token, nil
}

func (s UserService) RegisterUser(input dto.RegisterRequest) (*dto.UserResponse, *utils.JWTToken, *utils.APIStatus) {

	existingUser, _ := s.UserRepo.Authentication(input.Username)
	if existingUser != nil {
		return nil, nil, enums.StatusUserAlreadyExists
	}
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		s.Log.Error().Msg(err.Error())
		return nil, nil, enums.StatusInternalServerError
	}

	user := &entities.User{
		Username: input.Username,
		Password: string(hashedPassword),
		Role:     enums.RoleUser,
	}

	if err := s.UserRepo.Register(user); err != nil {
		s.Log.Error().Msg(err.Error())
		return nil, nil, enums.StatusInternalServerError
	}

	claims := &utils.JWTClaims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(
				time.Now().Add(s.Config.JWTDureation),
			),
		},
	}

	token, err := configs.MarshalClaims(s.Config.JWTSecret, claims)
	if err != nil {
		s.Log.Error().Msg(err.Error())
		return nil, nil, enums.StatusInternalServerError
	}

	return &dto.UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Role:     user.Role,
	}, token, nil
}
