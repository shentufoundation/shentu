package cli_test

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"

	shentuapp "github.com/shentufoundation/shentu/v2/app"
	"github.com/shentufoundation/shentu/v2/x/oracle/types"
)

func TestOracleQueryOnlyCLI(t *testing.T) {
	app := shentuapp.Setup(t, false)
	root := &cobra.Command{Use: "shentud"}
	tx := &cobra.Command{Use: "tx"}
	root.AddCommand(tx, &cobra.Command{Use: "query"})
	require.NoError(t, app.AutoCliOpts().EnhanceRootCommand(root))

	for _, cmd := range tx.Commands() {
		require.NotEqual(t, types.ModuleName, cmd.Name())
	}
	for _, name := range []string{"operator", "operators", "withdraws", "task", "response", "tx-task", "tx-response", "params"} {
		cmd, _, err := root.Find([]string{"query", types.ModuleName, name})
		require.NoError(t, err)
		require.Equal(t, name, cmd.Name())
	}
}
