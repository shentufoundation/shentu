package keeper_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"cosmossdk.io/math"

	shentuapp "github.com/shentufoundation/shentu/v2/app"
	"github.com/shentufoundation/shentu/v2/x/oracle/keeper"
	oracletype "github.com/shentufoundation/shentu/v2/x/oracle/types"
)

func TestMigrate3to4SetsMainnetParams(t *testing.T) {
	app := shentuapp.Setup(t, false)
	ctx := app.BaseApp.NewContext(false)

	oldTaskParams := oracletype.NewTaskParams(
		24*time.Hour,
		99,
		math.NewInt(1),
		math.NewInt(2),
		math.NewInt(3),
		math.NewInt(4),
		math.LegacyNewDecWithPrec(25, 2),
	)
	oldPoolParams := oracletype.NewLockedPoolParams(100, 1)
	app.OracleKeeper.SetTaskParams(ctx, oldTaskParams)
	app.OracleKeeper.SetLockedPoolParams(ctx, oldPoolParams)

	migrator := keeper.NewMigrator(app.OracleKeeper)
	require.NoError(t, migrator.Migrate3to4(ctx))

	expectedTaskParams := oracletype.NewTaskParams(
		30*time.Minute,
		20,
		math.NewInt(50),
		math.NewInt(50),
		math.NewInt(1),
		math.NewInt(100),
		math.LegacyNewDecWithPrec(50, 2),
	)
	expectedPoolParams := oracletype.NewLockedPoolParams(30, 50000)
	require.Equal(t, expectedTaskParams, app.OracleKeeper.GetTaskParams(ctx))
	require.Equal(t, expectedPoolParams, app.OracleKeeper.GetLockedPoolParams(ctx))
}
