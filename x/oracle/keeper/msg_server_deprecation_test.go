package keeper_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	shentuapp "github.com/shentufoundation/shentu/v2/app"
	"github.com/shentufoundation/shentu/v2/x/oracle/keeper"
	"github.com/shentufoundation/shentu/v2/x/oracle/types"
)

func TestDeprecatedOracleMessages(t *testing.T) {
	app := shentuapp.Setup(t, false)
	ctx := context.Background()
	server := keeper.NewMsgServerImpl(app.OracleKeeper)

	_, err := server.CreateOperator(ctx, &types.MsgCreateOperator{})
	require.ErrorIs(t, err, types.ErrOracleDeprecated)

	_, err = server.AddCollateral(ctx, &types.MsgAddCollateral{})
	require.ErrorIs(t, err, types.ErrOracleDeprecated)

	_, err = server.CreateTask(ctx, &types.MsgCreateTask{})
	require.ErrorIs(t, err, types.ErrOracleDeprecated)

	_, err = server.CreateTxTask(ctx, &types.MsgCreateTxTask{})
	require.ErrorIs(t, err, types.ErrOracleDeprecated)
}
