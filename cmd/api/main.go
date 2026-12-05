package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"deepdive-api/internal/application/usecase"
	"deepdive-api/internal/auth"
	"deepdive-api/internal/config"
	"deepdive-api/internal/driven/postgres"
	"deepdive-api/internal/driving"
	"deepdive-api/internal/driving/handler"
	"deepdive-api/internal/migrate"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("no se pudo cargar la configuración", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()

	var pool *pgxpool.Pool
	if cfg.Database.URL != "" {
		if err := migrate.Up(cfg.Database.URL); err != nil {
			slog.Error("error aplicando migraciones", "error", err)
			os.Exit(1)
		}
		slog.Info("migraciones aplicadas")

		pool, err = pgxpool.New(ctx, cfg.Database.URL)
		if err != nil {
			slog.Error("error creando el pool de base de datos", "error", err)
			os.Exit(1)
		}
		defer pool.Close()

		if err := pool.Ping(ctx); err != nil {
			slog.Error("error conectando a la base de datos", "error", err)
			os.Exit(1)
		}
		slog.Info("conexión a la base de datos establecida")
	} else {
		slog.Warn("no hay URL de base de datos configurada: se omiten migraciones y conexión")
	}

	server := handler.NewServer()
	var authService *auth.Service
	if pool != nil {
		adapters := postgres.NewAdaptersFromPool(pool)
		authService = auth.NewService(
			adapters.Auth,
			auth.NewTokenService(cfg.JWT.Secret, cfg.JWT.Expiration, cfg.JWT.RefreshExpiration),
			auth.NewRateLimiter(),
			auth.CookieSettings{
				Name:     cfg.Cookie.Name,
				Path:     cfg.Cookie.Path,
				Domain:   cfg.Cookie.Domain,
				Secure:   cfg.Cookie.Secure,
				HTTPOnly: cfg.Cookie.HTTPOnly,
				SameSite: cfg.Cookie.SameSite,
			},
		)
		registerFishSighting := usecase.NewRegisterFishSighting(adapters.Sightings, adapters.Fish)
		getWindByDays := usecase.NewGetDeepDiveByDays(adapters.WindConditions)
		searchGeoByID := usecase.NewSearchGeographicalByID(adapters.GeographicalLocation)
		searchDiveDayByID := usecase.NewSearchDiveDayByID(adapters.DiveDays, getWindByDays)
		searchFish := usecase.NewSearchFish(adapters.Fish)
		getFishing := usecase.NewGetFishing(adapters.Fishing)

		server.BaitsUC = usecase.NewGetBaits(adapters.Baits)
		server.CreateConfigurationUC = usecase.NewCreateConfiguration(adapters.Configurations)
		server.DeleteConfigurationUC = usecase.NewDeleteConfiguration(adapters.Configurations)
		server.GetConfigurationListUC = usecase.NewGetConfigurationList(adapters.Configurations)
		server.GetConfigurationPaginatedUC = usecase.NewGetConfigurationPaginated(adapters.Configurations)
		server.UpdateConfigurationUC = usecase.NewUpdateConfiguration(adapters.Configurations)

		server.CreateDiveDayUC = usecase.NewCreateDiveDay(searchGeoByID, adapters.DiveDays, adapters.TideTables)
		server.UpdateDiveDayUC = usecase.NewUpdateDiveDay(searchGeoByID, adapters.DiveDays, adapters.TideTables)
		server.DeleteDiveDayUC = usecase.NewDeleteDiveDay(adapters.DiveDays)
		server.SearchDiveDayByIDUC = searchDiveDayByID
		server.SearchDiveDaysByFiltersUC = usecase.NewSearchDiveDaysByFilters(adapters.DiveDays)
		server.SearchDiveDaysByYearUC = usecase.NewSearchDiveDaysByYear(adapters.DiveDays)

		server.CreateFishUC = usecase.NewCreateFish(adapters.Fish, registerFishSighting)
		server.EditFishUC = usecase.NewEditFish(adapters.Fish)
		server.GetFishDetailsUC = usecase.NewGetFishDetails(adapters.Fish)
		server.GetFishListUC = usecase.NewGetFishList(adapters.Fish)

		server.CreateFishingUC = usecase.NewCreateFishing(adapters.Fishing, searchDiveDayByID, registerFishSighting)
		server.EditFishingUC = usecase.NewEditFishing(getFishing, searchFish, searchDiveDayByID, adapters.Fishing)
		server.DeleteFishingUC = usecase.NewDeleteFishing(adapters.Fishing, searchDiveDayByID, registerFishSighting)
		server.GetFishingUC = getFishing

		server.CreateFishingDayUC = usecase.NewCreateFishingDay(searchGeoByID, adapters.FishingDays, adapters.TideTables)
		server.CreateFishingDayCatchUC = usecase.NewCreateFishingDayCatch(adapters.FishingDays, adapters.FishingDayCatches, adapters.Baits, registerFishSighting)
		server.DeleteFishingDayCatchUC = usecase.NewDeleteFishingDayCatch(adapters.FishingDayCatches, adapters.FishingDays, registerFishSighting)
		server.DeleteFishingDayUC = usecase.NewDeleteFishingDay(adapters.FishingDays)
		server.EditFishingDayCatchUC = usecase.NewEditFishingDayCatch(adapters.FishingDayCatches, adapters.Baits)
		server.GetFishingDayCatchUC = usecase.NewGetFishingDayCatch(adapters.FishingDayCatches)
		server.GetFishingDayUC = usecase.NewGetFishingDayByID(adapters.FishingDays, getWindByDays)
		server.SearchFishingDaysByFilterUC = usecase.NewSearchFishingDaysByFilters(adapters.FishingDays)
		server.SearchFishingDaysByYearUC = usecase.NewSearchFishingDaysByYear(adapters.FishingDays)

		server.CreateGeographicalUC = usecase.NewCreateGeographicalLocation(adapters.GeographicalLocation)
		server.DeleteGeographicalUC = usecase.NewDeleteGeographicalLocation(adapters.GeographicalLocation)
		server.EditGeographicalUC = usecase.NewEditGeographicalLocation(adapters.GeographicalLocation)
		server.SearchAllGeographicalUC = usecase.NewSearchAllGeographical(adapters.GeographicalLocation)

		server.GetWindByDaysUC = getWindByDays
	}

	router := driving.NewRouter(cfg, server, authService)
	srv := &http.Server{
		Addr:              ":" + cfg.Server.Port,
		Handler:           router,
		ReadHeaderTimeout: cfg.Server.ReadHeaderTimeout,
	}

	go func() {
		slog.Info("servidor escuchando", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("error en el servidor", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("error al apagar el servidor", "error", err)
	}
	slog.Info("servidor detenido")
}
