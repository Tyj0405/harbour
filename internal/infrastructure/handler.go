package infrastructure

import (
	"net/http"
	"time"

	"github.com/anchoranger/harbour/gen/harbour/anchorage/v1/anchoragev1connect"
	"github.com/anchoranger/harbour/gen/harbour/berth/v1/berthv1connect"
	"github.com/anchoranger/harbour/gen/harbour/channel/v1/channelv1connect"
	"github.com/anchoranger/harbour/gen/harbour/container_yard/v1/container_yardv1connect"
	"github.com/anchoranger/harbour/gen/harbour/infrastructure/v1/infrastructurev1connect"
	"github.com/anchoranger/harbour/gen/harbour/liquid_tank/v1/liquid_tankv1connect"
	"github.com/anchoranger/harbour/gen/harbour/port/v1/portv1connect"
	"github.com/anchoranger/harbour/gen/harbour/report/v1/reportv1connect"
	"github.com/anchoranger/harbour/gen/harbour/storage/v1/storagev1connect"
	"github.com/anchoranger/harbour/gen/harbour/terminal/v1/terminalv1connect"
	"github.com/anchoranger/harbour/gen/harbour/warehouse/v1/warehousev1connect"
	"github.com/anchoranger/harbour/gen/harbour/wharf/v1/wharfv1connect"
	reporthandler "github.com/anchoranger/harbour/internal/application/report"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/grpchealth/v2"
	"connectrpc.com/grpcreflect/v2"
	"connectrpc.com/validate"
	"github.com/go-redis/redis_rate/v10"
	"github.com/redis/go-redis/v9"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/gen/harbour/role/v1/rolev1connect"
	"github.com/anchoranger/harbour/gen/harbour/user/v1/userv1connect"
	infrastructurehandler "github.com/anchoranger/harbour/internal/application/infrastructure"
	anchoragehandler "github.com/anchoranger/harbour/internal/application/infrastructure/anchorage"
	berthhandler "github.com/anchoranger/harbour/internal/application/infrastructure/berth"
	channelhandler "github.com/anchoranger/harbour/internal/application/infrastructure/channel"
	porthandler "github.com/anchoranger/harbour/internal/application/infrastructure/port"
	terminalhandler "github.com/anchoranger/harbour/internal/application/infrastructure/terminal"
	wharfhandler "github.com/anchoranger/harbour/internal/application/infrastructure/wharf"
	rolehandler "github.com/anchoranger/harbour/internal/application/role"
	storagehandler "github.com/anchoranger/harbour/internal/application/storage"
	containeryardhandler "github.com/anchoranger/harbour/internal/application/storage/containeryard"
	liquidtankhandler "github.com/anchoranger/harbour/internal/application/storage/liquidtank"
	warehousehandler "github.com/anchoranger/harbour/internal/application/storage/warehouse"
	userhandler "github.com/anchoranger/harbour/internal/application/user"

	tenanthandler "github.com/anchoranger/harbour/internal/application/tenant"

	"github.com/anchoranger/harbour/gen/harbour/address/v1/addressv1connect"
	addresshandler "github.com/anchoranger/harbour/internal/application/address"

	"github.com/anchoranger/harbour/gen/harbour/company/v1/companyv1connect"
	companyhandler "github.com/anchoranger/harbour/internal/application/company"

	"github.com/anchoranger/harbour/gen/harbour/vessel/v1/vesselv1connect"

	accounthandler "github.com/anchoranger/harbour/internal/application/account"

	"github.com/anchoranger/harbour/gen/harbour/account/v1/accountv1connect"

	movementhandler "github.com/anchoranger/harbour/internal/application/movement/handlers"
	shippinghandler "github.com/anchoranger/harbour/internal/application/shipping/handlers"

	"github.com/anchoranger/harbour/internal/notification"

	"github.com/anchoranger/harbour/internal/infrastructure/email"

	"github.com/anchoranger/harbour/gen/harbour/file/v1/filev1connect"
	filehandler "github.com/anchoranger/harbour/internal/application/file"
	vesselhandler "github.com/anchoranger/harbour/internal/application/vessel"
	"github.com/anchoranger/harbour/internal/infrastructure/file"

	"github.com/anchoranger/harbour/gen/harbour/incident/v1/incidentv1connect"
	cargohandler "github.com/anchoranger/harbour/internal/application/cargo/handlers"
	dashboardhandler "github.com/anchoranger/harbour/internal/application/dashboard"

	"github.com/anchoranger/harbour/gen/harbour/auth/v1/authv1connect"
	"github.com/anchoranger/harbour/gen/harbour/cargo/v1/cargov1connect"
	"github.com/anchoranger/harbour/gen/harbour/container/v1/containerv1connect"
	"github.com/anchoranger/harbour/gen/harbour/dashboard/v1/dashboardv1connect"
	"github.com/anchoranger/harbour/gen/harbour/notification/v1/notificationv1connect"
	"github.com/anchoranger/harbour/gen/harbour/shipping/list/v1/listv1connect"
	"github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1/movementv1connect"
	"github.com/anchoranger/harbour/gen/harbour/task/v1/taskv1connect"
	"github.com/anchoranger/harbour/gen/harbour/tenant/v1/tenantv1connect"
	authhandler "github.com/anchoranger/harbour/internal/application/auth/handlers"
	containerhandler "github.com/anchoranger/harbour/internal/application/container/handlers"
	incidenthandler "github.com/anchoranger/harbour/internal/application/incident/handlers"
	notificationhandler "github.com/anchoranger/harbour/internal/application/notification/handlers"
	taskhandler "github.com/anchoranger/harbour/internal/application/task/handlers"
	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
	"github.com/anchoranger/harbour/internal/infrastructure/interceptor"
)

func NewHandler(pool *database.Pool, redis *redis.Client, logger *otelzap.Logger, global env.GlobalConfig) http.Handler {
	checker := grpchealth.NewStaticChecker(
		reportv1connect.ReportServiceName,
		authv1connect.AuthServiceName,
		incidentv1connect.IncidentServiceName,
		tenantv1connect.TenantServiceName,
		filev1connect.FileServiceName,
		cargov1connect.CargoServiceName,
		containerv1connect.ContainerServiceName,
		dashboardv1connect.UserDashboardServiceName,
		dashboardv1connect.DashboardServiceName,
		notificationv1connect.UserNotificationServiceName,
		notificationv1connect.AdminNotificationServiceName,
		listv1connect.ShippingListServiceName,
		movementv1connect.ShippingMovementServiceName,
		taskv1connect.TaskServiceName,
	)

	jwtManager := auth.NewJwtManager(auth.JwtConfiguration{
		AccessToken: auth.JwtTokenConfiguration{
			SecretKey: []byte(global.Jwt.Access.EncryptKey),
			ExpireIn:  time.Duration(global.Jwt.Access.ExpireSeconds) * time.Second,
		},
		RefreshToken: auth.JwtTokenConfiguration{
			SecretKey: []byte(global.Jwt.Refresh.EncryptKey),
			ExpireIn:  time.Duration(global.Jwt.Refresh.ExpireSeconds) * time.Second,
		},
	})
	authManager := auth.NewAuthManager(pool, redis, jwtManager)

	filestore := file.GetLocalFileStore(global.Filestore.Filepath)

	notificationDispatcher := notification.NewNotificationDispatch()

	emailClient := email.NewClient(global.Smtp.Host, global.Smtp.Port, global.Smtp.Username, global.Smtp.Password, email.Address{Name: global.Smtp.FromName, Email: global.Smtp.FromMail}, global.Smtp.GetHeadersMap())

	redisRateLimiter := redis_rate.NewLimiter(redis)

	server := connect.NewServer(
		interceptor.NewRateLimitInterceptor(redisRateLimiter),
		interceptor.NewAuthInterceptor(authManager),
		validate.NewServerInterceptor(),
	)
	if global.Environment == env.DevEnvironment {
		grpcreflect.Register(server)
	}
	grpchealth.Register(server, checker)
	reportv1connect.RegisterReportServiceHandler(server, reporthandler.NewHandler(pool, logger))
	incidentv1connect.RegisterIncidentServiceHandler(server, incidenthandler.NewHandler(pool, logger, notificationDispatcher))
	accountv1connect.RegisterAccountServiceHandler(server, accounthandler.NewHandler(pool, logger, emailClient, authManager))
	authv1connect.RegisterAuthServiceHandler(server, authhandler.NewHandler(pool, logger, authManager, emailClient, redisRateLimiter))
	tenantv1connect.RegisterTenantServiceHandler(server, tenanthandler.NewHandler(pool, logger))
	filev1connect.RegisterFileServiceHandler(server, filehandler.NewHandler(pool, logger, filestore))
	cargov1connect.RegisterCargoServiceHandler(server, cargohandler.NewHandler(pool, logger))
	containerv1connect.RegisterContainerServiceHandler(server, containerhandler.NewHandler(pool, logger))
	dashboardv1connect.RegisterUserDashboardServiceHandler(server, dashboardhandler.NewHandler(pool, logger))
	dashboardv1connect.RegisterDashboardServiceHandler(server, &dashboardv1connect.UnimplementedDashboardServiceHandler{})
	notificationv1connect.RegisterUserNotificationServiceHandler(server, notificationhandler.NewUserHandler(pool, logger))
	notificationv1connect.RegisterAdminNotificationServiceHandler(server, notificationhandler.NewAdminHandler(pool, logger))
	listv1connect.RegisterShippingListServiceHandler(server, shippinghandler.NewListHandler(pool, logger))
	movementv1connect.RegisterShippingMovementServiceHandler(server, movementhandler.NewMovementHandler(pool, logger))
	taskv1connect.RegisterTaskServiceHandler(server, taskhandler.NewHandler(pool, logger, notificationDispatcher))
	vesselv1connect.RegisterVesselServiceHandler(server, vesselhandler.NewHandler(pool, logger))
	companyv1connect.RegisterCompanyServiceHandler(server, companyhandler.NewHandler(pool, logger))
	addressv1connect.RegisterAddressServiceHandler(server, addresshandler.NewHandler(pool, logger))
	rolev1connect.RegisterRoleServiceHandler(server, rolehandler.NewHandler(pool, logger))
	userv1connect.RegisterUserServiceHandler(server, userhandler.NewHandler(pool, logger))
	infrastructurev1connect.RegisterInfrastructureServiceHandler(server, infrastructurehandler.NewHandler(pool, logger))
	portv1connect.RegisterPortServiceHandler(server, porthandler.NewHandler(pool, logger))
	terminalv1connect.RegisterTerminalServiceHandler(server, terminalhandler.NewHandler(pool, logger))
	anchoragev1connect.RegisterAnchorageServiceHandler(server, anchoragehandler.NewHandler(pool, logger))
	channelv1connect.RegisterChannelServiceHandler(server, channelhandler.NewHandler(pool, logger))
	wharfv1connect.RegisterWharfServiceHandler(server, wharfhandler.NewHandler(pool, logger))
	berthv1connect.RegisterBerthServiceHandler(server, berthhandler.NewHandler(pool, logger))
	storagev1connect.RegisterStorageServiceHandler(server, storagehandler.NewHandler(pool, logger))
	warehousev1connect.RegisterWarehouseServiceHandler(server, warehousehandler.NewHandler(pool, logger))
	container_yardv1connect.RegisterContainerYardServiceHandler(server, containeryardhandler.NewHandler(pool, logger))
	liquid_tankv1connect.RegisterLiquidTankServiceHandler(server, liquidtankhandler.NewHandler(pool, logger))

	mux := http.NewServeMux()
	connecthttp.Mount(mux, server)

	return mux
}
