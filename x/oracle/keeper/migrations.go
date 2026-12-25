package keeper

import (
	"time"

	"cosmossdk.io/math"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/shentufoundation/shentu/v2/x/oracle/types"
)

// Migrator is a struct for handling in-place store migrations.
type Migrator struct {
	keeper Keeper
}

// NewMigrator returns a new Migrator.
func NewMigrator(keeper Keeper) Migrator {
	return Migrator{keeper: keeper}
}

// Migrate1to2 migrates from version 1 to 2.
func (m Migrator) Migrate1to2(_ sdk.Context) error {
	return nil
}

// Migrate2to3 migrates from version 2 to 3.
func (m Migrator) Migrate2to3(_ sdk.Context) error {
	return nil
}

// Migrate3to4 sets the Oracle parameters used by the Shentu mainnet.
func (m Migrator) Migrate3to4(ctx sdk.Context) error {
	// NOTE: These values are read from the Shentu mainnet Oracle params query.
	// They are pinned here so the legacy params store can be deleted in the same
	// v2.21 upgrade. This migration intentionally targets the mainnet state.
	taskParams := types.NewTaskParams(
		30*time.Minute,
		20,
		math.NewInt(50),
		math.NewInt(50),
		math.NewInt(1),
		math.NewInt(100),
		math.LegacyNewDecWithPrec(50, 2),
	)
	poolParams := types.NewLockedPoolParams(30, 50000)

	m.keeper.SetTaskParams(ctx, taskParams)
	m.keeper.SetLockedPoolParams(ctx, poolParams)
	return nil
}
