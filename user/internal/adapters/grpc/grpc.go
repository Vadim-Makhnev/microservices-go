package grpc

import (
	"context"
	"errors"

	"github.com/Vadim-Makhnev/microservices-go/internal/application/core/domain"
	userpb "github.com/Vadim-Makhnev/microservices-proto/golang/user"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (a *Adapter) InsertUser(ctx context.Context, req *userpb.InsertUserRequest) (*emptypb.Empty, error) {

	user := &domain.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}

	v := domain.NewValidator()

	v.Check(user.Name != "", "name", "name must be provided")
	v.Check(user.Email != "", "email", "must be provided")
	v.Check(len(user.Password) >= 8, "password", "password length must be greater than 7")

	if !v.Valid() {
		st := status.New(codes.InvalidArgument, "validation failed")
		vd := &errdetails.BadRequest{}
		for field, msg := range v.Errors {
			vd.FieldViolations = append(vd.FieldViolations, &errdetails.BadRequest_FieldViolation{
				Field:       field,
				Description: msg,
			})
		}
		st, err := st.WithDetails(vd)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to add error details: %v", err)
		}
		return nil, st.Err()
	}

	err := a.api.RegisterUser(ctx, user)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrUserAlreadyExists):
			return nil, status.Error(codes.AlreadyExists, domain.ErrUserAlreadyExists.Error())
		default:
			return nil, status.Error(codes.Internal, "internal server error")
		}
	}

	return &emptypb.Empty{}, nil
}
