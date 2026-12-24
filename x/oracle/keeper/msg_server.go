package keeper

import (
	"context"

	"github.com/shentufoundation/shentu/v2/x/oracle/types"
)

type msgServer struct{}

// NewMsgServerImpl keeps legacy Oracle messages routable without granting access to state.
func NewMsgServerImpl(_ Keeper) types.MsgServer {
	return msgServer{}
}

var _ types.MsgServer = msgServer{}

func (msgServer) CreateOperator(context.Context, *types.MsgCreateOperator) (*types.MsgCreateOperatorResponse, error) {
	return nil, types.ErrOracleDeprecated
}

func (msgServer) RemoveOperator(context.Context, *types.MsgRemoveOperator) (*types.MsgRemoveOperatorResponse, error) {
	return nil, types.ErrOracleDeprecated
}

func (msgServer) AddCollateral(context.Context, *types.MsgAddCollateral) (*types.MsgAddCollateralResponse, error) {
	return nil, types.ErrOracleDeprecated
}

func (msgServer) ReduceCollateral(context.Context, *types.MsgReduceCollateral) (*types.MsgReduceCollateralResponse, error) {
	return nil, types.ErrOracleDeprecated
}

func (msgServer) WithdrawReward(context.Context, *types.MsgWithdrawReward) (*types.MsgWithdrawRewardResponse, error) {
	return nil, types.ErrOracleDeprecated
}

func (msgServer) CreateTask(context.Context, *types.MsgCreateTask) (*types.MsgCreateTaskResponse, error) {
	return nil, types.ErrOracleDeprecated
}

func (msgServer) TaskResponse(context.Context, *types.MsgTaskResponse) (*types.MsgTaskResponseResponse, error) {
	return nil, types.ErrOracleDeprecated
}

func (msgServer) DeleteTask(context.Context, *types.MsgDeleteTask) (*types.MsgDeleteTaskResponse, error) {
	return nil, types.ErrOracleDeprecated
}

func (msgServer) CreateTxTask(context.Context, *types.MsgCreateTxTask) (*types.MsgCreateTxTaskResponse, error) {
	return nil, types.ErrOracleDeprecated
}

func (msgServer) TxTaskResponse(context.Context, *types.MsgTxTaskResponse) (*types.MsgTxTaskResponseResponse, error) {
	return nil, types.ErrOracleDeprecated
}

func (msgServer) DeleteTxTask(context.Context, *types.MsgDeleteTxTask) (*types.MsgDeleteTxTaskResponse, error) {
	return nil, types.ErrOracleDeprecated
}
