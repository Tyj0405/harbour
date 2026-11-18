package account

import (
	"context"
	"errors"
	"fmt"

	. "github.com/icza/gox/gox"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/anchoranger/harbour/internal/mapper"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	accountv1 "github.com/anchoranger/harbour/gen/harbour/account/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

type twoFactorMethods struct {
	sms   *models.SmsCode
	email *models.EmailCode
	totp  *models.AuthenticatorApp
}

func (handler *AccountHandler) ViewAccountTwoFactor(ctx context.Context, _ *accountv1.ViewAccountTwoFactorRequest) (*accountv1.ViewAccountTwoFactorResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	if !userContext.IsAuthenticated(auth.AuthenticationStateFull) {
		return nil, common.ErrNeedFullAuthentication
	}

	methods, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*twoFactorMethods, error) {
		var methods twoFactorMethods

		queries := models.New(tx)

		sms, err := queries.GetUserSmsCode(ctx, userContext.UserId)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		if err == nil {
			methods.sms = sms
		}

		email, err := queries.GetUserEmailCode(ctx, userContext.UserId)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		if err == nil {
			methods.email = email
		}

		totp, err := queries.GetUserAuthenticatorApp(ctx, userContext.UserId)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		if err == nil {
			methods.totp = totp
		}

		return &methods, nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to get account user %d 2fa methods: %v", userContext.UserId, err))
		return nil, err
	}

	return &accountv1.ViewAccountTwoFactorResponse{
		Sms: IfFunc(methods.sms != nil, func() *typesv1.UserSMS2FA {
			return &typesv1.UserSMS2FA{EnabledAt: timestamppb.New(methods.sms.CreatedAt)}
		}, mapper.NilFunc),
		Email: IfFunc(methods.email != nil, func() *typesv1.UserEmail2FA {
			return &typesv1.UserEmail2FA{EnabledAt: timestamppb.New(methods.email.CreatedAt)}
		}, mapper.NilFunc),
		Totp: IfFunc(methods.totp != nil, func() *typesv1.UserTotp2FA {
			return &typesv1.UserTotp2FA{
				Name:      methods.totp.Name,
				Secret:    methods.totp.Secret,
				EnabledAt: timestamppb.New(methods.totp.CreatedAt),
			}
		}, mapper.NilFunc),
	}, nil
}
