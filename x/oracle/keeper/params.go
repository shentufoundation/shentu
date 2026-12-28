package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/shentufoundation/shentu/v2/x/oracle/types"
)

// SetTaskParams stores the current task parameters in the oracle store.
func (k Keeper) SetTaskParams(ctx context.Context, taskParams types.TaskParams) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	store := k.storeService.OpenKVStore(sdkCtx)
	bz := k.cdc.MustMarshalLengthPrefixed(&taskParams)
	if err := store.Set(types.ParamsStoreKeyTaskParams, bz); err != nil {
		panic(err)
	}
}

// GetTaskParams gets the current task parameters from the oracle store.
func (k Keeper) GetTaskParams(ctx context.Context) types.TaskParams {
	var taskParams types.TaskParams
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	store := k.storeService.OpenKVStore(sdkCtx)
	bz, err := store.Get(types.ParamsStoreKeyTaskParams)
	if err != nil || bz == nil {
		return taskParams
	}
	k.cdc.MustUnmarshalLengthPrefixed(bz, &taskParams)
	return taskParams
}

// SetLockedPoolParams stores the current locked pool parameters in the oracle store.
func (k Keeper) SetLockedPoolParams(ctx context.Context, poolParams types.LockedPoolParams) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	store := k.storeService.OpenKVStore(sdkCtx)
	bz := k.cdc.MustMarshalLengthPrefixed(&poolParams)
	if err := store.Set(types.ParamsStoreKeyPoolParams, bz); err != nil {
		panic(err)
	}
}

// GetLockedPoolParams gets the current locked pool parameters from the oracle store.
func (k Keeper) GetLockedPoolParams(ctx context.Context) types.LockedPoolParams {
	var poolParams types.LockedPoolParams
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	store := k.storeService.OpenKVStore(sdkCtx)
	bz, err := store.Get(types.ParamsStoreKeyPoolParams)
	if err != nil || bz == nil {
		return poolParams
	}
	k.cdc.MustUnmarshalLengthPrefixed(bz, &poolParams)
	return poolParams
}
