package main

import (
	"context"

	ggapp "github.com/ggsrc/gglib/app"
	gggrpc "github.com/ggsrc/gglib/grpc"
	ggresource "github.com/ggsrc/gglib/resource"
	ggcache "github.com/ggsrc/gglib/resource/cache"
	ggwpgx "github.com/ggsrc/gglib/resource/wpgx"
	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog/log"
	"github.com/stumble/wpgx"
	"google.golang.org/grpc/reflection"

	pb "{{ cookiecutter.go_module_path.strip('/') }}/api/go/{{ cookiecutter.project_name.strip().replace('-', '_') }}/v1"
	"{{ cookiecutter.go_module_path.strip('/') }}/internal/config"
	"{{ cookiecutter.go_module_path.strip('/') }}/internal/svc"
)

func main() {
	ctx := context.Background()
	if err := run(ctx); err != nil {
		log.Fatal().Err(err).Msg("{{ cookiecutter.project_name.strip() }} stopped")
	}
}

// run follows gglib/app's lifecycle: New answers the health probes (alive,
// not ready) from the start, Init waits for Postgres and Redis however long
// they take, and Run serves until SIGTERM, then drains and stops everything.
// All settings are read first, so a missing or malformed one is an error
// before anything starts, not a panic.
func run(ctx context.Context) error {
	var c config.Config
	if err := envconfig.Process("{{ cookiecutter.project_name.strip().replace("-", "_") }}", &c); err != nil {
		return err
	}
	wpgx, err := newWPGX()
	if err != nil {
		return err
	}
	cache, err := newCache(c.AppName)
	if err != nil {
		return err
	}
	grpcServer, err := newGRPCServer()
	if err != nil {
		return err
	}

	a, err := ggapp.New(ctx,
		ggapp.WithServerName(c.AppName),
		ggapp.WithDebug(c.Debug),
	)
	if err != nil {
		return err
	}

	// Register dependencies before the resources that use them: resources
	// stop in reverse order.
	resourceManager := ggresource.NewResourceManager([]ggresource.Resource{wpgx, cache})
	if err := a.Init(ctx, resourceManager); err != nil {
		return err
	}

	wpgxCache := cache.GetDCache()
	// set max memory cache ttl to offload traffic from redis.
	if err := wpgxCache.SetMemCacheMaxTTLSeconds(c.MemCacheMaxTTLSeconds); err != nil {
		return err
	}

	{{ cookiecutter.project_name.strip().replace("-", "_") }} := svc.NewService(wpgx.GetPool(), wpgxCache, cache.GetRedisClient(), &c)

	reflection.Register(grpcServer.Server())
	pb.RegisterGServiceServer(grpcServer.Server(), {{ cookiecutter.project_name.strip().replace("-", "_") }})

	return a.Run(ctx, grpcServer, resourceManager)
}

func newWPGX() (*ggwpgx.WPGX, error) {
	var wpgxConfig wpgx.Config
	if err := envconfig.Process("postgres", &wpgxConfig); err != nil {
		return nil, err
	}
	return ggwpgx.NewWPGXWithOptions(
		ggwpgx.WithConfig(&wpgxConfig),
	), nil
}

func newCache(appName string) (*ggcache.Cache, error) {
	var redisConfig ggcache.RedisConfig
	if err := envconfig.Process("redis", &redisConfig); err != nil {
		return nil, err
	}
	var dcacheConfig ggcache.DCacheConfig
	if err := envconfig.Process("dcache", &dcacheConfig); err != nil {
		return nil, err
	}
	return ggcache.NewCacheWithOptions(
		ggcache.WithAppName(appName),
		ggcache.WithRedisConfig(&redisConfig),
		ggcache.WithDCacheConfig(&dcacheConfig),
	), nil
}

func newGRPCServer() (*gggrpc.Server, error) {
	var grpcConfig gggrpc.ServerConfig
	if err := envconfig.Process("grpc", &grpcConfig); err != nil {
		return nil, err
	}
	return gggrpc.NewServerWithOptions(
		gggrpc.WithServerVerbose(grpcConfig.Verbose),
		gggrpc.WithServerDebug(grpcConfig.Debug),
		gggrpc.WithServerPort(grpcConfig.Port),
	), nil
}
