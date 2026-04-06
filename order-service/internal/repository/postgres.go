package repository

import (
	"database/sql"
	"order-service/internal/domain"
)

type PostgresOrderRepository struct {
	db *sql.DB
}

func NewPostgresOrderRepository(db *sql.DB) *PostgresOrderRepository {
	return &PostgresOrderRepository{db: db}
}

func (r *PostgresOrderRepository) Create(order *domain.Order) error {
	query := `INSERT INTO orders (id, customer_id, item_name, amount, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.Exec(query,
		order.ID,
		order.CustomerID,
		order.ItemName,
		order.Amount,
		order.Status,
		order.CreatedAt,
	)
	return err
}

func (r *PostgresOrderRepository) GetByID(id string) (*domain.Order, error) {
	query := `SELECT id, customer_id, item_name, amount, status, created_at FROM orders WHERE id = $1`
	row := r.db.QueryRow(query, id)

	var o domain.Order
	err := row.Scan(&o.ID, &o.CustomerID, &o.ItemName, &o.Amount, &o.Status, &o.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrOrderNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (r *PostgresOrderRepository) UpdateStatus(id string, status string) error {
	query := `UPDATE orders SET status = $1 WHERE id = $2`
	result, err := r.db.Exec(query, status, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrOrderNotFound
	}
	return nil
}

func (r *PostgresOrderRepository) GetByIdempotencyKey(key string) (*domain.Order, error) {
	query := `SELECT o.id, o.customer_id, o.item_name, o.amount, o.status, o.created_at
		FROM orders o JOIN idempotency_keys ik ON o.id = ik.order_id
		WHERE ik.idempotency_key = $1`
	row := r.db.QueryRow(query, key)

	var o domain.Order
	err := row.Scan(&o.ID, &o.CustomerID, &o.ItemName, &o.Amount, &o.Status, &o.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &o, nil
}

func (r *PostgresOrderRepository) GetStats() (*domain.OrderStats, error) {
	query := `SELECT
		COUNT(*) AS total,
		COUNT(*) FILTER (WHERE status = 'Pending') AS pending,
		COUNT(*) FILTER (WHERE status = 'Paid') AS paid,
		CASE WHEN COUNT(*) FILTER (WHERE status = 'Failed') > 0 THEN 1 ELSE 0 END AS failed,
		CASE WHEN COUNT(*) FILTER (WHERE status = 'Cancelled') > 0 THEN 1 ELSE 0 END AS cancelled
	FROM orders`

	var stats domain.OrderStats
	err := r.db.QueryRow(query).Scan(&stats.Total, &stats.Pending, &stats.Paid, &stats.Failed, &stats.Cancelled)
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

func (r *PostgresOrderRepository) CreateWithIdempotencyKey(order *domain.Order, key string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `INSERT INTO orders (id, customer_id, item_name, amount, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`
	_, err = tx.Exec(query,
		order.ID, order.CustomerID, order.ItemName, order.Amount, order.Status, order.CreatedAt,
	)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`INSERT INTO idempotency_keys (idempotency_key, order_id) VALUES ($1, $2)`, key, order.ID)
	if err != nil {
		return err
	}

	return tx.Commit()
}
