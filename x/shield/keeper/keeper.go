package keeper

import (
	"cosmossdk.io/core/store"

	"github.com/cosmos/cosmos-sdk/codec"

	"github.com/shentufoundation/shentu/v2/x/shield/types"
)

// Keeper implements the shield keeper.
type Keeper struct {
	storeService store.KVStoreService
	cdc          codec.BinaryCodec
	ak           types.AccountKeeper
	bk           types.BankKeeper
}

// NewKeeper creates a shield keeper.
func NewKeeper(
	cdc codec.BinaryCodec,
	storeService store.KVStoreService,
	ak types.AccountKeeper,
	bk types.BankKeeper,
) Keeper {
	return Keeper{
		storeService: storeService,
		cdc:          cdc,
		ak:           ak,
		bk:           bk,
	}
}
