package mariadb

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	config "redis-service/internal/config"
	"redis-service/internal/model"
	"redis-service/internal/store"
	"time"

	// ★ 이 줄이 반드시 있어야 함
	_ "github.com/go-sql-driver/mysql"
)

type Config struct {
	Enabled  bool
	User     string
	Password string
	Host     string
	Port     int
	DBName   string
}

type repository struct {
	db *sql.DB
}

type mockRepository struct{}

func New(cfg Config) (store.Repository, error) {

	if !cfg.Enabled {
		return &mockRepository{}, nil
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&charset=utf8mb4,utf8",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &repository{db: db}, nil
}

// main repo
func (r *repository) FindRequestData(ctx context.Context, inputData model.RequestData) (model.RequestData, error) {
	log.Printf("FindRequestData called with URL: %s", inputData.RequestURL)
	const q = `SELECT API_CD, API_GROUP_CD, TARGET_URI FROM SID_API_DTL_MNG WHERE API_PATH = ? AND USG_YN = 'Y' AND API_TYP_CD = '00' LIMIT 1`

	err := r.db.QueryRowContext(ctx, q, inputData.RequestURL).Scan(
		&inputData.ApiCode,
		&inputData.ApiGroupCode,
		&inputData.RequestHost,
	)
	/**
	if err == sql.ErrNoRows {
		return inputData, nil // 없을 경우 빈 문자열
	}
	*/
	if err != nil {
		log.Printf("DB query error: %v", err)
		return inputData, err
	}

	return inputData, nil
}
func (r *repository) ExistKey(ctx context.Context, prefix, key string) (bool, error) {
	log.Printf("ExistKey called with prefix: %s, key: %s", prefix, key)
	const q = `SELECT EXISTS ( SELECT 1 FROM SID_SESS_KEY_MNG WHERE BIZ_SRVC_CD = ? AND SESS_KEY = ? AND USG_YN = 'Y')`
	var exists int
	if err := r.db.QueryRowContext(ctx, q, prefix, key).Scan(&exists); err != nil {
		return false, err
	}

	return exists == 1, nil
}

func (r *repository) ExistConfig(ctx context.Context, configKey string) (bool, error) {
	const q = `SELECT EXISTS ( SELECT 1 FROM SID_API_EST_MNG WHERE API_GROUP_CD = ? AND VALUE = ? AND USG_YN = 'Y')`
	var exists int
	if err := r.db.QueryRowContext(ctx, q, config.AppConfig.Application.GroupCode, configKey).Scan(&exists); err != nil {
		return false, err
	}
	return exists == 1, nil
}

func (r *repository) Close() error {
	return r.db.Close()
}

// mockRepo
func (m *mockRepository) FindRequestData(ctx context.Context, inputData model.RequestData) (model.RequestData, error) {
	inputData.ApiCode = "003"
	return inputData, nil
}

func (m *mockRepository) ExistKey(ctx context.Context, prefix, key string) (bool, error) {
	return true, nil
}

func (m *mockRepository) ExistConfig(ctx context.Context, config string) (bool, error) {
	return true, nil
}

func (m *mockRepository) Close() error {
	return nil
}
