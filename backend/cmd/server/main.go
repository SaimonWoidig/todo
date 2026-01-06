package main

import (
	"context"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"

	root "github.com/SaimonWoidig/todo/backend"
	"github.com/SaimonWoidig/todo/backend/pkg/api"
	"github.com/SaimonWoidig/todo/backend/pkg/config"
	"github.com/SaimonWoidig/todo/backend/pkg/repository"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httplog/v3"
	slogstrict "github.com/go-swiss/slog-strict"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/tern/v2/migrate"
	nethttpmw "github.com/oapi-codegen/nethttp-middleware"
	"github.com/spf13/viper"
	pgxUUID "github.com/vgarvardt/pgx-google-uuid/v5"
)

func main() {
	ctx := context.Background()

	rootCtx, rootCancel := context.WithCancel(ctx)
	defer rootCancel()

	l := slogstrict.FromSlog(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{AddSource: true})))
	slog.SetDefault(l.ToSlog())

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("config")
	viper.SetEnvPrefix("TODO_APP")
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		l.Error(rootCtx, "unable to load config", err)
		panic(err)
	}
	cfg := &config.Config{}
	if err := viper.Unmarshal(cfg); err != nil {
		l.Error(rootCtx, "config unmarshalling failed", err)
		panic(err)
	}

	dbSlogAttrs := slog.Group("database", slog.String("host", cfg.Database.Host), slog.Int("port", cfg.Database.Port), slog.String("database", cfg.Database.DatabaseName))
	l.Info(rootCtx, "connecting to database", dbSlogAttrs)
	dbConnCfg, err := pgxpool.ParseConfig(cfg.Database.GetConnectionString())
	if err != nil {
		l.Error(rootCtx, "error while parsing connection string", err)
		panic(err)
	}
	dbConnCfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		pgxUUID.Register(conn.TypeMap())
		return nil
	}
	db, err := pgxpool.NewWithConfig(rootCtx, dbConnCfg)
	if err != nil {
		l.Error(rootCtx, "cannot connect to database", err, dbSlogAttrs)
		panic(err)
	}
	defer func() {
		db.Close()
		l.Info(rootCtx, "database connection was shutdown", dbSlogAttrs)
	}()
	func() {
		pingCtx, pingCancel := context.WithTimeout(rootCtx, 5*time.Second)
		defer pingCancel()
		if err := db.Ping(pingCtx); err != nil {
			l.Error(rootCtx, "database ping failed", err, dbSlogAttrs)
			panic(err)
		}
		l.Info(rootCtx, "connected to database", dbSlogAttrs)
	}()

	if err := migrations(rootCtx, l, db); err != nil {
		l.Error(rootCtx, "error while running migrations", err)
		panic(err)
	}

	r := chi.NewRouter()

	middleware.RequestIDHeader = "X-Request-ID"
	logMw := httplog.RequestLogger(l.ToSlog(), &httplog.Options{
		RecoverPanics:     true,
		Schema:            httplog.SchemaOTEL.Concise(false),
		LogRequestHeaders: []string{middleware.RequestIDHeader},
	})

	oapiSpec, err := api.GetSwagger()
	if err != nil {
		l.Error(rootCtx, "error loading openapi spec", err)
		panic(err)
	}
	oapiValidatingMw := nethttpmw.OapiRequestValidatorWithOptions(oapiSpec, &nethttpmw.Options{
		DoNotValidateServers: true,
		ErrorHandlerWithOpts: api.NewMiddlewareErrorHandlerFunc(l),
	})

	corsCfg := cors.Options{
		AllowedOrigins:   []string{"http://*", "https://*"},
		AllowedMethods:   []string{"HEAD", "GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders:   []string{"Accept", "Content-Type", middleware.RequestIDHeader},
		AllowCredentials: false,
		MaxAge:           300,
	}
	corsMw := cors.New(corsCfg).Handler

	r.Use(
		middleware.RequestID,
		logMw,
		corsMw,
		oapiValidatingMw,
	)

	todoRepo := repository.NewTodoRepository(db)

	ssi := api.NewTodoApi(l, todoRepo)
	si := api.NewStrictHandlerWithOptions(ssi, []api.StrictMiddlewareFunc{}, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  nil,
		ResponseErrorHandlerFunc: nil,
	})
	h := api.HandlerWithOptions(si, api.ChiServerOptions{
		BaseRouter:       r,
		ErrorHandlerFunc: api.NewHandlerErrorHandlerFunc(l),
	})

	srv := &http.Server{
		Addr:        cfg.Server.Addr,
		Handler:     h,
		BaseContext: func(net.Listener) context.Context { return rootCtx },
	}

	intrCtx, intrCancel := signal.NotifyContext(rootCtx, os.Interrupt)
	defer intrCancel()

	go func() {
		l.Info(rootCtx, "starting server", slog.String("addr", cfg.Server.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			l.Error(rootCtx, "error while listening http", err)
			panic(err)
		}
	}()

	<-intrCtx.Done()
	rootCancel()

	l.Info(rootCtx, "got interrupt, shutting down server")
	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, 5*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		l.Error(rootCtx, "couldn't shut down server", err)
		panic(err)
	}

	l.Info(rootCtx, "server was shutdown")
}

func migrations(ctx context.Context, l slogstrict.Logger, db *pgxpool.Pool) error {
	l.Info(ctx, "running database migrations")

	migrationsConn, err := db.Acquire(ctx)
	if err != nil {
		l.Error(ctx, "cannot acquire connection for migrations", err)
		return err
	}
	defer migrationsConn.Release()

	m, err := migrate.NewMigrator(ctx, migrationsConn.Conn(), "database_changelog")
	if err != nil {
		l.Error(ctx, "error while running database migrations", err)
		return err
	}

	migrationsSubDir := "migrations"
	migrationsFS, err := fs.Sub(root.FS, migrationsSubDir)
	if err != nil {
		l.Error(ctx, "failed to load migrations filesystem", err)
		return err
	}

	if err := m.LoadMigrations(migrationsFS); err != nil {
		l.Error(ctx, "cannot load database migrations", err)
		return err
	}

	m.OnStart = func(seq int32, name, dir, sqlQuery string) {
		l.Info(ctx, "running migration", slog.Int("seq", int(seq)), slog.String("name", name), slog.String("direction", dir))
		l.Debug(ctx, "raw migration query", slog.String("sql", sqlQuery))
	}

	if err := m.Migrate(ctx); err != nil {
		l.Error(ctx, "error while running migration", err)
		return err
	}

	l.Info(ctx, "ran all database migrations")

	return nil
}
