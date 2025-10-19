package store

import (
	"context"
	"redis-service/internal/model"
)

/**
// 트랜잭션 묶음
type TxRepository interface {
	FindRequestData(ctx context.Context, inputData model.RequestData) (model.RequestData, error)
	ExistAPIGroup(ctx context.Context, inputData model.RequestData) (bool, error)
}
*/

type Repository interface {
	//WithTx(ctx context.Context, options *sql.TxOptions, fn func(TxRepository) error) error
	FindRequestData(ctx context.Context, inputData model.RequestData) (model.RequestData, error)
	ExistKey(ctx context.Context, prefix, key string) (bool, error)
	ExistConfig(ctx context.Context, config string) (bool, error)
	Close() error
}
