package task

import (
	"context"
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/stafiprotocol/solana-go-sdk/client"
	"github.com/stafiprotocol/solana-go-sdk/rsolprog"
	"github.com/stafiprotocol/solana-go-sdk/types"
)

func (task *Task) EraNew() error {
	epochInfo, err := task.client.GetEpochInfo(context.Background(), client.CommitmentFinalized)
	if err != nil {
		return err
	}
	stakeManager, err := task.client.GetStakeManager(context.Background(), task.cfg.StakeManagerAddress)
	if err != nil {
		return err
	}

	if stakeManager.LatestEra >= uint64(epochInfo.Epoch) {
		return nil
	}

	if !isEmpty(&stakeManager.EraProcessData) {
		return nil
	}

	res, err := task.client.GetLatestBlockhash(context.Background(), client.GetLatestBlockhashConfig{
		Commitment: client.CommitmentConfirmed,
	})
	if err != nil {
		return fmt.Errorf("eranew get latest blockhash: %w", err)
	}

	rawTx, err := types.CreateRawTransaction(types.CreateRawTransactionParam{
		Instructions: []types.Instruction{
			rsolprog.EraNew(
				task.stakeManagerProgramID,
				task.stakeManager,
			),
		},
		Signers:         []types.Account{task.feePayerAccount},
		FeePayer:        task.feePayerAccount.PublicKey,
		RecentBlockHash: res.Blockhash,
	})
	if err != nil {
		return fmt.Errorf("eranew create raw tx: %w", err)
	}
	txHash, err := task.client.SendRawTransaction(context.Background(), rawTx)
	if err != nil {
		return fmt.Errorf("eranew send raw tx: %w", err)
	}

	logrus.Infof("EraNew send tx hash: %s, newEra: %d", txHash, stakeManager.LatestEra+1)
	if waitErr := task.waitTx(txHash); waitErr != nil {
		stakeManagerNew, err := task.client.GetStakeManager(context.Background(), task.cfg.StakeManagerAddress)
		if err != nil {
			return err
		}
		if stakeManagerNew.LatestEra > stakeManager.LatestEra {
			logrus.Infof("EraNew success")
			return nil
		}

		return waitErr
	}
	logrus.Infof("EraNew success")

	return nil
}
