package keeper_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	sdk "github.com/cosmos/cosmos-sdk/types"

	shentuapp "github.com/shentufoundation/shentu/v2/app"
	"github.com/shentufoundation/shentu/v2/x/oracle/types"
)

func TestDeprecatedOracleMessages(t *testing.T) {
	app := shentuapp.Setup(t, false)
	ctx := app.BaseApp.NewContext(false)
	coins := sdk.NewCoins(sdk.NewInt64Coin("uctk", 100000))
	hash := make([]byte, 32)
	msgs := []sdk.Msg{
		types.NewMsgCreateOperator(acc1, coins, acc2, "operator"),
		types.NewMsgRemoveOperator(acc1, acc2),
		types.NewMsgAddCollateral(acc1, coins),
		types.NewMsgReduceCollateral(acc1, coins),
		types.NewMsgWithdrawReward(acc1),
		types.NewMsgCreateTask("contract", "function", coins, "", acc1, 20, time.Hour),
		types.NewMsgTaskResponse("contract", "function", 50, acc1),
		types.NewMsgDeleteTask("contract", "function", false, acc1),
		types.NewMsgCreateTxTask(acc1, "chain", []byte("tx"), coins, time.Unix(100, 0).UTC()),
		types.NewMsgTxTaskResponse(hash, 50, acc1),
		types.NewMsgDeleteTxTask(hash, acc1),
	}

	for _, msg := range msgs {
		t.Run(sdk.MsgTypeURL(msg), func(t *testing.T) {
			// Historical transactions must still decode and route to the deprecation error.
			bz, err := app.AppCodec().MarshalInterface(msg)
			require.NoError(t, err)
			var decoded sdk.Msg
			require.NoError(t, app.AppCodec().UnmarshalInterface(bz, &decoded))
			require.IsType(t, msg, decoded)

			handler := app.MsgServiceRouter().Handler(decoded)
			require.NotNil(t, handler)
			result, err := handler(ctx, decoded)
			require.ErrorIs(t, err, types.ErrOracleDeprecated)
			require.Nil(t, result)
		})
	}
}
