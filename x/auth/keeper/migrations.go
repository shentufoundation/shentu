package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	v6 "github.com/cosmos/cosmos-sdk/x/auth/migrations/v6"
	v7 "github.com/cosmos/cosmos-sdk/x/auth/migrations/v7"

	"github.com/cosmos/gogoproto/grpc"

	"github.com/shentufoundation/shentu/v2/x/auth/types"
)

// Migrator is a struct for handling in-place store migrations.
type Migrator struct {
	authkeeper.AccountKeeper
	keeper      Keeper
	queryServer grpc.Server
}

// NewMigrator returns a new Migrator.
func NewMigrator(am authkeeper.AccountKeeper, keeper Keeper, queryServer grpc.Server) Migrator {
	return Migrator{
		AccountKeeper: am,
		keeper:        keeper,
		queryServer:   queryServer,
	}
}

// Migrate1to2 migrates from version 1 to 2.
func (m Migrator) Migrate1to2(_ sdk.Context) error {
	//var iterErr error
	//
	//m.keeper.ak.IterateAccounts(ctx, func(account sdktypes.AccountI) (stop bool) {
	//	mvacc, ok := account.(*types.ManualVestingAccount)
	//	if !ok {
	//		return false
	//	}
	//	vestedCoins := mvacc.VestedCoins
	//
	//	dvAcc, err := vestingtypes.NewDelayedVestingAccount(
	//		mvacc.BaseAccount, mvacc.OriginalVesting, math.MaxInt64)
	//
	//	wb, err := v2.MigrateAccount(ctx, dvAcc, m.queryServer)
	//	if err != nil {
	//		iterErr = err
	//		return true
	//	}
	//
	//	if wb == nil {
	//		return false
	//	}
	//
	//	dvAcc, ok = wb.(*vestingtypes.DelayedVestingAccount)
	//	if !ok {
	//		return false
	//	}
	//	unlocker, err := sdk.AccAddressFromBech32(mvacc.Unlocker)
	//	if err != nil {
	//		panic(err)
	//	}
	//	newmvacc := types.NewManualVestingAccount(dvAcc.BaseAccount, dvAcc.OriginalVesting, vestedCoins, unlocker)
	//
	//	m.keeper.ak.SetAccount(ctx, newmvacc)
	//	return false
	//})
	//
	//return iterErr
	return nil
}

// Migrate2to3 migrates from consensus version 2 to version 3. Specifically, for each account
// we index the account's ID to their address.
func (m Migrator) Migrate2to3(_ sdk.Context) error {
	return nil
}

// Migrate5To6 applies the SDK account-number migration and updates the unlocker address of ManualVestingAccounts.
func (m Migrator) Migrate5To6(ctx sdk.Context) error {
	if err := v6.Migrate(ctx, m.keeper.storeService, m.AccountKeeper.AccountNumber); err != nil {
		return err
	}

	var iterErr error

	// Old unlocker address to match
	oldUnlocker := "shentu1uzchr7k5t3suyge3gfzddapq6jsw554vddr0ds"
	// New unlocker address to set, multisig address
	newUnlocker := "shentu1f05dgzhprlw0cqjfpdlj26q8k3yrn3x7l7wyx7"

	m.keeper.ak.IterateAccounts(ctx, func(account sdk.AccountI) (stop bool) {
		// Check if the account is a ManualVestingAccount
		mvacc, ok := account.(*types.ManualVestingAccount)
		if !ok {
			return false
		}

		// Only migrate if the current unlocker matches the old address
		if mvacc.Unlocker != oldUnlocker {
			return false
		}

		// Update the unlocker address
		mvacc.Unlocker = newUnlocker

		// Save the updated account
		m.keeper.ak.SetAccount(ctx, mvacc)
		return false
	})

	return iterErr
}

// Migrate6To7 applies the SDK auth parameter migration.
func (m Migrator) Migrate6To7(ctx sdk.Context) error {
	return v7.Migrate(ctx, m.AccountKeeper.Params)
}
