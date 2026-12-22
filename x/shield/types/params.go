package types

import (
	"fmt"

	"cosmossdk.io/math"
)

// parameter keys
var (
	ParamStoreKeyStakingShieldRate = []byte("stakingshieldrateparams")
)

func validateStakingShieldRateParams(i interface{}) error {
	v, ok := i.(math.LegacyDec)
	if !ok {
		return fmt.Errorf("invalid parameter type: %T", i)
	}
	if v.LTE(math.LegacyZeroDec()) {
		return fmt.Errorf("staking shield rate should be greater than 0")
	}
	return nil
}
