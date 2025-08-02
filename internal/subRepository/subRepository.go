package subRepository

import (
	"EffectiveMobileSubscriptionTest/internal/domain"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"go.uber.org/zap"
	"strconv"
	"strings"
)

var (
	notFound = errors.New("Not Found")
)

type DBExecutor interface {
	QueryRowContext(context.Context, string, ...interface{}) *sql.Row
	ExecContext(context.Context, string, ...interface{}) (sql.Result, error)
	QueryContext(context.Context, string, ...interface{}) (*sql.Rows, error)
}

type SubRepository struct {
	db        DBExecutor
	zapLogger *zap.Logger
}

func NewSubRepository(db *sql.DB, zapLogger *zap.Logger) *SubRepository {
	return &SubRepository{db, zapLogger}
}

func (r *SubRepository) CreateSubscription(ctx context.Context, subInput domain.SubscriptionInput) (*domain.Subscription, error) {
	const op = "internal.subRepository.subRepository.CreateSubscription"

	tx, err := r.db.(*sql.DB).BeginTx(ctx, nil)
	if err != nil {
		r.zapLogger.Error("Error starting transaction",
			zap.Error(err),
			zap.String("location", op))
		return nil, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`INSERT INTO service_types (name)
         SELECT LOWER(TRIM($1))
         WHERE NOT EXISTS (
             SELECT 1 FROM service_types WHERE LOWER(TRIM(name)) = LOWER(TRIM($1))
         )`,
		subInput.ServiceName)
	if err != nil {
		r.zapLogger.Error("Error inserting service type",
			zap.Error(err),
			zap.String("location", op))
		return nil, err
	}

	var subOutput domain.Subscription
	err = tx.QueryRowContext(ctx,
		`INSERT INTO services (service_type_id, price, user_id, start_date, end_date)
         VALUES (
             (SELECT id FROM service_types WHERE LOWER(TRIM(name)) = LOWER(TRIM($1))),
             $2, $3, $4, $5
         )
        RETURNING id, (SELECT name FROM service_types WHERE id = service_type_id), price, user_id, start_date, end_date`,
		subInput.ServiceName,
		subInput.Price,
		subInput.UserID,
		subInput.StartDate,
		subInput.EndDate).Scan(
		&subOutput.ID,
		&subOutput.ServiceName,
		&subOutput.Price,
		&subOutput.UserID,
		&subOutput.StartDate,
		&subOutput.EndDate)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, notFound
		}
		r.zapLogger.Error("Error inserting service type",
			zap.Error(err),
			zap.String("location", op))
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		r.zapLogger.Error("Error committing transaction",
			zap.Error(err),
			zap.String("location", op))
		return nil, err
	}

	return &subOutput, nil
}

func (r *SubRepository) GetSubscription(uuidID string) (*domain.Subscription, error) {
	const op = "internal.subRepository.subRepository.GetSubscription"

	query := `SELECT 
        s.id, 
        st.name AS service_name, 
        s.price, 
        s.user_id, 
        s.start_date, 
        s.end_date
        FROM services s
        JOIN service_types st ON s.service_type_id = st.id
        WHERE s.id = $1
		`

	var subOutput domain.Subscription

	row := r.db.QueryRowContext(context.Background(), query, uuidID)

	if err := row.Scan(&subOutput.ID,
		&subOutput.ServiceName,
		&subOutput.Price,
		&subOutput.UserID,
		&subOutput.StartDate,
		&subOutput.EndDate); err != nil {
		if err == sql.ErrNoRows {
			return nil, notFound
		}
		r.zapLogger.Error("Error getting service type",
			zap.Error(err),
			zap.String("location", op))
		return nil, err
	}

	if row.Err() != nil {
		r.zapLogger.Error("Error getting service type",
			zap.Error(row.Err()),
			zap.String("location", op))
		return nil, row.Err()
	}

	return &subOutput, nil
}

func (r *SubRepository) UpdateSubscription(ctx context.Context, uuidID string, update *domain.SubscriptionUpdate) (*domain.Subscription, error) {
	const op = "internal.subRepository.subRepository.UpdateSubscription"

	tx, err := r.db.(*sql.DB).BeginTx(ctx, nil)
	if err != nil {
		r.zapLogger.Error("Error starting transaction",
			zap.Error(err),
			zap.String("location", op))
		return nil, err
	}
	defer tx.Rollback()

	var query strings.Builder
	args := make([]interface{}, 0)
	argPos := 1

	query.WriteString("UPDATE services SET ")

	if update.ServiceName != nil {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO service_types (name)
             SELECT LOWER(TRIM($1))
             WHERE NOT EXISTS (
                 SELECT 1 FROM service_types WHERE LOWER(TRIM(name)) = LOWER(TRIM($1))
             )`,
			*update.ServiceName)
		if err != nil {
			r.zapLogger.Error("Error inserting service type",
				zap.Error(err),
				zap.String("location", op))
			return nil, err
		}

		query.WriteString(fmt.Sprintf("service_type_id = (SELECT id FROM service_types WHERE LOWER(TRIM(name)) = LOWER(TRIM($%d))), ", argPos))
		args = append(args, *update.ServiceName)
		argPos++
	}

	if update.Price != nil {
		query.WriteString(fmt.Sprintf("price = $%d, ", argPos))
		args = append(args, *update.Price)
		argPos++
	}
	if update.StartDate != nil {
		query.WriteString(fmt.Sprintf("start_date = $%d, ", argPos))
		args = append(args, *update.StartDate)
		argPos++
	}
	if update.EndDate != nil {
		query.WriteString(fmt.Sprintf("end_date = $%d, ", argPos))
		args = append(args, *update.EndDate)
		argPos++
	}

	queryStr := strings.TrimSuffix(query.String(), ", ")

	queryStr += fmt.Sprintf(" WHERE id = $%d RETURNING id, (SELECT name FROM service_types WHERE id = service_type_id), price, user_id, start_date, end_date", argPos)
	args = append(args, uuidID)

	var sub domain.Subscription
	err = tx.QueryRowContext(ctx, queryStr, args...).Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		&sub.EndDate,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound
		}
		r.zapLogger.Error("Error getting service type",
			zap.Error(err),
			zap.String("location", op))
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		r.zapLogger.Error("Error committing transaction",
			zap.Error(err),
			zap.String("location", op))
		return nil, err
	}

	return &sub, nil
}

func (r *SubRepository) DeleteSubscription(ctx context.Context, uuidID string) error {
	const op = "internal.subRepository.subRepository.DeleteSubscription"

	query := `DELETE FROM services WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, uuidID)
	if err != nil {
		r.zapLogger.Error("Error deleting service record",
			zap.Error(err),
			zap.String("location", op))
		return err
	}

	return nil
}

func (r *SubRepository) ListSubscriptions(ctx context.Context, pagination *domain.SubscriptionPaginationList) (*[]domain.Subscription, error) {
	const op = "internal.subRepository.subRepository.GetAllSubscriptions"

	query := `
        SELECT 
            s.id, 
            st.name AS service_name, 
            s.price, 
            s.user_id, 
            s.start_date, 
            s.end_date
        FROM services s
        JOIN service_types st ON s.service_type_id = st.id
        ORDER BY s.id
        LIMIT $1 OFFSET $2
    `

	limit, err := strconv.Atoi(pagination.Limit)
	if err != nil {
		r.zapLogger.Error("Error converting limit to int",
			zap.Error(err),
			zap.String("location", op))
		return nil, err
	}

	offset, err := strconv.Atoi(pagination.Offset)
	if err != nil {
		r.zapLogger.Error("Error converting offset to int",
			zap.Error(err),
			zap.String("location", op))
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		r.zapLogger.Error("Error querying rows",
			zap.Error(err),
			zap.String("location", op))
		return nil, err
	}
	defer rows.Close()

	var subscriptions []domain.Subscription
	for rows.Next() {
		var sub domain.Subscription
		if err := rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&sub.EndDate,
		); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, notFound
			}
			r.zapLogger.Error("Error getting subscriptions",
				zap.Error(err),
				zap.String("location", op))
			return nil, err
		}
		subscriptions = append(subscriptions, sub)
	}

	if err := rows.Err(); err != nil {
		r.zapLogger.Error("Error getting subscription",
			zap.Error(err),
			zap.String("location", op))
		return nil, err
	}

	return &subscriptions, nil
}

func (r *SubRepository) GetSubscriptionsTotalCost(ctx context.Context, subCost *domain.SubscriptionCost) (int, error) {
	const op = "internal.subRepository.subRepository.GetSubscriptionsTotalCost"

	tx, err := r.db.(*sql.DB).BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  true,
	})
	if err != nil {
		r.zapLogger.Error("Error starting transaction",
			zap.Error(err),
			zap.String("location", op))
		return 0, err
	}
	defer tx.Rollback()

	query := `
        SELECT COALESCE(SUM(s.price), 0)
        FROM services s
        JOIN service_types st ON s.service_type_id = st.id
        WHERE s.start_date <= $1 AND s.end_date >= $2
    `

	args := []interface{}{subCost.EndDate, subCost.StartDate}
	argPos := 3

	if subCost.UserID != nil {
		query += fmt.Sprintf(" AND s.user_id = $%d", argPos)
		args = append(args, subCost.UserID)
		argPos++
	}

	if subCost.ServiceName != nil {
		query += fmt.Sprintf(" AND LOWER(TRIM(st.name)) = LOWER(TRIM($%d))", argPos)
		args = append(args, subCost.ServiceName)
		argPos++
	}

	var totalCost int
	err = tx.QueryRowContext(ctx, query, args...).Scan(&totalCost)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, notFound
		}
		r.zapLogger.Error("Error getting service type",
			zap.Error(err),
			zap.String("location", op))
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		r.zapLogger.Error("Error committing transaction",
			zap.Error(err),
			zap.String("location", op))
		return 0, err
	}

	return totalCost, nil
}
