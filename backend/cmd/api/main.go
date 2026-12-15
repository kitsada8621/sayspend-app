// Command api is the composition root of the SaySpend REST API.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
	// The container image has no timezone database.
	_ "time/tzdata"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"

	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
	apihttp "github.com/kitsada8621/sayspend-app/internal/handler/http"
	"github.com/kitsada8621/sayspend-app/internal/infrastructure/config"
	llmclient "github.com/kitsada8621/sayspend-app/internal/infrastructure/llm"
	"github.com/kitsada8621/sayspend-app/internal/infrastructure/mail"
	"github.com/kitsada8621/sayspend-app/internal/infrastructure/postgres"
	"github.com/kitsada8621/sayspend-app/internal/infrastructure/security"
	"github.com/kitsada8621/sayspend-app/internal/usecase/auth"
	"github.com/kitsada8621/sayspend-app/internal/usecase/chat"
	"github.com/kitsada8621/sayspend-app/internal/usecase/consent"
	"github.com/kitsada8621/sayspend-app/internal/usecase/expense"
	"github.com/kitsada8621/sayspend-app/internal/usecase/fixedcost"
	"github.com/kitsada8621/sayspend-app/internal/usecase/income"
	"github.com/kitsada8621/sayspend-app/internal/usecase/label"
	"github.com/kitsada8621/sayspend-app/internal/usecase/link"
	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
	"github.com/kitsada8621/sayspend-app/internal/usecase/month"
	"github.com/kitsada8621/sayspend-app/internal/usecase/proposal"
	"github.com/kitsada8621/sayspend-app/internal/usecase/user"
	"github.com/kitsada8621/sayspend-app/migrations"
)

const listenAddress = ":8080"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("api stopped", "error", err.Error())
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	// Local development only: in containers the variables are already set.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		// The parse error may quote a line of the file, which can hold a secret.
		return errors.New("cannot load the local env file")
	}

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool, migrations.FS); err != nil {
		return err
	}

	clock := valueobject.NewClock(time.Now, cfg.Location)
	users := postgres.NewUserRepository(pool)
	hasher := security.NewArgon2id()
	service, err := auth.NewService(
		users,
		postgres.NewRefreshTokenRepository(pool),
		hasher,
		security.NewJWT(cfg.JWTSigningKey, time.Now),
		time.Now,
	)
	if err != nil {
		return err
	}
	if cfg.SeedAdmin.Enabled {
		created, err := service.SeedAdmin(ctx, cfg.SeedAdmin.Email, cfg.SeedAdmin.Password)
		if err != nil {
			return fmt.Errorf("seed admin: %w", err)
		}
		logger.Info("auth event", "event", "seedAdmin", "created", created)
	}

	logger.Info("api starting", "address", listenAddress, "currentMonth", clock.CurrentMonth().String())

	links := link.Config{
		BaseURL:          cfg.AppBaseURL,
		InvitationTTL:    cfg.InvitationLinkTTL,
		PasswordResetTTL: cfg.PasswordResetLinkTTL,
	}
	if cfg.SMTP.Host != "" {
		links.Mailer = mail.NewSMTP(cfg.SMTP)
	}

	expenses := postgres.NewExpenseRepository(pool)
	incomes := postgres.NewIncomeRepository(pool)
	fixedCosts := postgres.NewFixedCostRepository(pool)
	keys, err := security.NewAESGCM(cfg.MasterEncryptionKey)
	if err != nil {
		return err
	}
	consents := consent.NewService(postgres.NewConsentRepository(pool), time.Now)
	months := month.NewService(incomes, fixedCosts, expenses, clock)
	expenseService := expense.NewService(expenses, clock)
	models := llmclient.NewClient()
	llmSettings := llm.NewService(postgres.NewLLMSettingsRepository(pool), consents, keys, models)
	incomeService := income.NewService(incomes, clock)
	fixedCostService := fixedcost.NewService(fixedCosts, clock)
	categories := label.NewService(postgres.NewCategoryRepository(pool))
	paymentMethods := label.NewService(postgres.NewPaymentMethodRepository(pool))
	proposals := proposal.NewService(postgres.NewProposalRepository(pool), expenseService, categories, paymentMethods,
		fixedCostService, incomeService,
		clock, time.Now)
	conversations := chat.NewService(postgres.NewConversationRepository(pool), llmSettings, models, chat.Readers{
		Months: months, Expenses: expenseService, FixedCosts: fixedCostService, Incomes: incomeService,
		Categories: categories, PaymentMethods: paymentMethods,
	}, proposals, clock, time.Now)
	app := apihttp.NewApp(logger, service, user.NewService(users, hasher),
		link.NewService(postgres.NewLinkRepository(pool), hasher, time.Now, links),
		categories,
		paymentMethods,
		expenseService,
		incomeService,
		fixedCostService,
		months,
		consents,
		llmSettings,
		conversations,
		proposals)
	return app.Listen(listenAddress, fiber.ListenConfig{
		GracefulContext:       ctx,
		DisableStartupMessage: true,
	})
}
