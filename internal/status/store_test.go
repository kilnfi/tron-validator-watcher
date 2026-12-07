package status

import (
	"testing"

	"github.com/kilnfi/tron-validator-watcher/internal/tron"
	"github.com/stretchr/testify/require"
)

func TestGet(t *testing.T) {
	t.Parallel()

	t.Run("Lists_SRs_Outside_The_Active_Set_Without_A_Slot", func(t *testing.T) {
		t.Parallel()

		store := NewStore()
		store.SetTotalSRs(27)
		store.SetValidators(tron.AccountList{
			{
				Address:     "TQzd66b9EFVHJfZK5AmiVhBjtJvXGeSPPZ",
				AccountName: "Kiln_Staking",
				Allowance:   1_500_000,
				WitnessInfo: &tron.Witness{Rank: 3, IsJobs: true, VoteCount: 200},
			},
			{
				Address:     "TFqEaQBVpJmc6y6sbvXgzu9zsXL1pTKw47",
				AccountName: "Trust_Nodes",
				WitnessInfo: &tron.Witness{Rank: 32, IsJobs: false, VoteCount: 100},
			},
		})

		status := store.Get()

		require.Len(t, status.Validators, 2)

		active := status.Validators[0]
		require.Equal(t, 3, active.Rank)
		require.True(t, active.IsActive)
		require.Positive(t, active.NextSlotInMs)
		require.InDelta(t, 1.5, active.RewardBalance, 1e-9)

		inactive := status.Validators[1]
		require.Equal(t, "Trust_Nodes", inactive.Name)
		require.Equal(t, 32, inactive.Rank)
		require.False(t, inactive.IsActive)
		require.Equal(t, int64(-1), inactive.NextSlotInMs)
		require.Equal(t, "Kiln_Staking", status.NextOurSlotLeader)
	})
}
