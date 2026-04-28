package task

import (
	"context"
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/stafiprotocol/solana-go-sdk/client"
	"github.com/stafiprotocol/solana-go-sdk/rsolprog"
	"github.com/stafiprotocol/solana-go-sdk/types"
)

func (task *Task) EraBond() error {
	stakeManager, err := task.client.GetStakeManager(context.Background(), task.cfg.StakeManagerAddress)
	if err != nil {
		return err
	}

	if !needBond(&stakeManager.EraProcessData) {
		return nil
	}

	res, err := task.client.GetLatestBlockhash(context.Background(), client.GetLatestBlockhashConfig{
		Commitment: client.CommitmentConfirmed,
	})
	if err != nil {
		return fmt.Errorf("erabond get latest blockhash: %w", err)
	}

	stakeAccount := types.NewAccount() //random account

	rawTx, err := types.CreateRawTransaction(types.CreateRawTransactionParam{
		Instructions: []types.Instruction{
			rsolprog.EraBond(
				task.stakeManagerProgramID,
				task.stakeManager,
				stakeManager.Validators[0], // use first validator
				task.stakePool,
				stakeAccount.PublicKey,
				task.feePayerAccount.PublicKey,
			),
		},
		Signers:         []types.Account{task.feePayerAccount, stakeAccount},
		FeePayer:        task.feePayerAccount.PublicKey,
		RecentBlockHash: res.Blockhash,
	})

	if err != nil {
		return fmt.Errorf("erabond create raw tx: %w", err)
	}
	txHash, err := task.client.SendRawTransaction(context.Background(), rawTx)
	if err != nil {
		return fmt.Errorf("erabond send raw tx: %w", err)
	}

	logrus.Infof("EraBond send tx hash: %s, stakeAccount: %s, bond: %d",
		txHash, stakeAccount.PublicKey.ToBase58(), stakeManager.EraProcessData.NeedBond)
	if waitErr := task.waitTx(txHash); waitErr != nil {
		stakeManagerNew, err := task.client.GetStakeManager(context.Background(), task.cfg.StakeManagerAddress)
		if err != nil {
			return err
		}
		if !needBond(&stakeManagerNew.EraProcessData) {
			logrus.Info("EraBond success")
			return nil
		}
		return waitErr
	}
	logrus.Info("EraBond success")

	return nil
}
