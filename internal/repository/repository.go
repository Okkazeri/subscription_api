package repository

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	logger "github/CRUD/internal/logger/sl"
	"github/CRUD/internal/models"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type SubscriptionRepo struct {
	db *sqlx.DB
}

func NewSubscriptionRepo(db *sqlx.DB) *SubscriptionRepo {
	return &SubscriptionRepo{db: db}
}

func (r *SubscriptionRepo) Create(ctx context.Context, s *models.Subscription) error {
	query := `
        INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date)
        VALUES (:id, :service_name, :price, :user_id, :start_date, :end_date)
    `
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	_, err := r.db.NamedExecContext(ctx, query, s)
	return err
}

func (r *SubscriptionRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	var sub models.Subscription
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id=$1`
	err := r.db.GetContext(ctx, &sub, query, id)
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *SubscriptionRepo) Update(ctx context.Context, s *models.Subscription) error {
	setValues := []string{}
	args := []interface{}{}
	argID := 1

	if s.ServiceName != "" {
		setValues = append(setValues, fmt.Sprintf("service_name=$%d", argID))
		args = append(args, s.ServiceName)
		argID++
	}
	if s.Price != 0 {
		setValues = append(setValues, fmt.Sprintf("price=$%d", argID))
		args = append(args, s.Price)
		argID++
	}
	if s.UserID != uuid.Nil {
		setValues = append(setValues, fmt.Sprintf("user_id=$%d", argID))
		args = append(args, s.UserID)
		argID++
	}
	if !s.StartDate.IsZero() {
		setValues = append(setValues, fmt.Sprintf("start_date=$%d", argID))
		args = append(args, s.StartDate)
		argID++
	}
	if s.EndDate != nil {
		setValues = append(setValues, fmt.Sprintf("end_date=$%d", argID))
		args = append(args, s.EndDate)
		argID++
	}

	if len(setValues) == 0 {
		return fmt.Errorf("no fields to update")
	}

	args = append(args, s.ID)
	query := fmt.Sprintf("UPDATE subscriptions SET %s WHERE id=$%d", strings.Join(setValues, ", "), argID)

	_, err := r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *SubscriptionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id=$1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *SubscriptionRepo) List(ctx context.Context, filter models.SubscriptionFilter) ([]models.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions`
	conditions := []string{}
	args := []interface{}{}
	argID := 1

	if filter.UserID != nil {
		conditions = append(conditions, fmt.Sprintf("user_id=$%d", argID))
		args = append(args, *filter.UserID)
		argID++
	}
	if filter.ServiceName != nil {
		conditions = append(conditions, fmt.Sprintf("service_name ILIKE $%d", argID))
		args = append(args, "%"+*filter.ServiceName+"%")
		argID++
	}
	if filter.StartDate != nil {
		conditions = append(conditions, fmt.Sprintf("start_date >= $%d", argID))
		args = append(args, *filter.StartDate)
		argID++
	}
	if filter.EndDate != nil {
		conditions = append(conditions, fmt.Sprintf("end_date <= $%d", argID))
		args = append(args, *filter.EndDate)
		argID++
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	var subs []models.Subscription
	err := r.db.SelectContext(ctx, &subs, query, args...)
	if err != nil {
		return nil, err
	}

	return subs, nil
}

func (r *SubscriptionRepo) GetTotalPrice(ctx context.Context, userID uuid.UUID, serviceName string, start, end time.Time) (int, error) {
	slog.Info("Executing GetTotalPrice", "user_id", userID, "service_name", serviceName, "start", start, "end", end)
	if end.Before(start) {
		slog.Error("Invalid date range", "start", start, "end", end)
		return 0, fmt.Errorf("end date must be after start date")
	}
	query := `
        SELECT id, service_name, price, user_id, start_date, end_date
        FROM subscriptions
        WHERE user_id = $1
          AND ($2 = '' OR service_name ILIKE $2)
          AND start_date <= $4
          AND (end_date >= $3 OR end_date IS NULL)
    `
	var subscriptions []models.Subscription
	err := r.db.SelectContext(ctx, &subscriptions, query, userID, "%"+serviceName+"%", start, end)
	if err != nil {
		slog.Error("Failed to fetch subscriptions", "user_id", userID, "service_name", serviceName, "start", start, "end", end, logger.Err(err))
		return 0, err
	}
	total := 0
	for _, sub := range subscriptions {
		subStartVal, err := sub.StartDate.Value()
		if err != nil {
			slog.Error("Error parsing StartDate", "subscription_id", sub.ID, logger.Err(err))
			continue
		}
		subStart, ok := subStartVal.(time.Time)
		if !ok {
			slog.Error("StartDate is not time.Time", "subscription_id", sub.ID, "type", fmt.Sprintf("%T", subStartVal))
			continue
		}
		if subStart.Before(start) {
			subStart = start
		}
		var subEnd time.Time
		if sub.EndDate == nil || sub.EndDate.IsZero() {
			subEnd = end
		} else {
			subEndVal, err := sub.EndDate.Value()
			if err != nil {
				slog.Error("Error parsing EndDate", "subscription_id", sub.ID, logger.Err(err))
				continue
			}
			subEnd, ok = subEndVal.(time.Time)
			if !ok {
				slog.Error("EndDate is not time.Time", "subscription_id", sub.ID, "type", fmt.Sprintf("%T", subEndVal))
				continue
			}
			if subEnd.After(end) {
				subEnd = end
			}
		}
		months := int64((subEnd.Year()-subStart.Year())*12 + int(subEnd.Month()) - int(subStart.Month()))
		if months < 1 {
			slog.Warn("Subscription not active in period", "subscription_id", sub.ID, "start", subStart, "end", subEnd)
			continue
		}
		subTotal := sub.Price * int(months)
		total += subTotal
		slog.Info("Processed subscription", "subscription_id", sub.ID, "service_name", sub.ServiceName, "price", sub.Price, "months", months, "sub_total", subTotal)
	}

	slog.Info("GetTotalPrice completed", "user_id", userID, "service_name", serviceName, "start", start, "end", end, "total", total)
	return total, nil
}
