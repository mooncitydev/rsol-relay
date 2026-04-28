package task

import (
	"context"
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/stafiprotocol/solana-go-sdk/client"
	"github.com/stafiprotocol/solana-go-sdk/rsolprog"
	"github.com/stafiprotocol/solana-go-sdk/types"
)

func (task *Task) EraUnbond() error {
	stakeManager, err := task.client.GetStakeManager(context.Background(), task.cfg.StakeManagerAddress)
	if err != nil {
		return err
	}

	if !needUnbond(&stakeManager.EraProcessData) {
		return nil
	}

	stakeAccount := stakeManager.StakeAccounts[0] // use first
	stakeAccountInfo, err := task.client.GetStakeAccountInfo(context.Background(), stakeAccount.ToBase58())
	if err != nil {
		return err
	}
	validator := stakeAccountInfo.StakeAccount.Info.Stake.Delegation.Voter

	res, err := task.client.GetLatestBlockhash(context.Background(), client.GetLatestBlockhashConfig{
		Commitment: client.CommitmentConfirmed,
	})
	if err != nil {
		return fmt.Errorf("eraunbond get latest blockhash: %w", err)
	}
	splitStakeAccount := types.NewAccount() //random account

	rawTx, err := types.CreateRawTransaction(types.CreateRawTransactionParam{
		Instructions: []types.Instruction{
			rsolprog.EraUnbond(
				task.stakeManagerProgramID,
				task.stakeManager,
				task.stakePool,
				stakeAccount,
				splitStakeAccount.PublicKey,
				validator,
				task.feePayerAccount.PublicKey,
			),
		},
		Signers:         []types.Account{task.feePayerAccount, splitStakeAccount},
		FeePayer:        task.feePayerAccount.PublicKey,
		RecentBlockHash: res.Blockhash,
	})

	if err != nil {
		return fmt.Errorf("eraunbond create raw tx: %w", err)
	}
	txHash, err := task.client.SendRawTransaction(context.Background(), rawTx)
	if err != nil {
		return fmt.Errorf("eraunbond send raw tx: %w", err)
	}

	logrus.Infof("EraUnbond send tx hash: %s, splitStakeAccount: %s, unbond: %d",
		txHash, splitStakeAccount.PublicKey.ToBase58(), stakeManager.EraProcessData.NeedUnbond)
	if waitErr := task.waitTx(txHash); waitErr != nil {
		stakeManagerNew, err := task.client.GetStakeManager(context.Background(), task.cfg.StakeManagerAddress)
		if err != nil {
			return err
		}
		if stakeManagerNew.EraProcessData.NeedUnbond < stakeManager.EraProcessData.NeedUnbond {
			logrus.Info("EraUnbond success")
			return nil
		}

		return waitErr
	}

	logrus.Info("EraUnbond success")
	return nil
}
