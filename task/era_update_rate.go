package task

import (
	"context"
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/stafiprotocol/solana-go-sdk/client"
	"github.com/stafiprotocol/solana-go-sdk/rsolprog"
	"github.com/stafiprotocol/solana-go-sdk/types"
)

func (task *Task) EraUpdataRate() error {
	stakeManager, err := task.client.GetStakeManager(context.Background(), task.cfg.StakeManagerAddress)
	if err != nil {
		return err
	}

	if !needUpdataRate(&stakeManager.EraProcessData) {
		return nil
	}

	res, err := task.client.GetLatestBlockhash(context.Background(), client.GetLatestBlockhashConfig{
		Commitment: client.CommitmentConfirmed,
	})
	if err != nil {
		return fmt.Errorf("eraupdaterate get latest blockhash: %w", err)
	}

	rSolMint := stakeManager.RSolMint

	rawTx, err := types.CreateRawTransaction(types.CreateRawTransactionParam{
		Instructions: []types.Instruction{
			rsolprog.EraUpdateRate(
				task.stakeManagerProgramID,
				task.stakeManager,
				task.stakePool,
				task.mintManager,
				rSolMint,
				task.feeRecipient,
				task.mintAuthority,
				task.mintManagerProgramID,
			),
		},
		Signers:         []types.Account{task.feePayerAccount},
		FeePayer:        task.feePayerAccount.PublicKey,
		RecentBlockHash: res.Blockhash,
	})

	if err != nil {
		return fmt.Errorf("eraupdaterate create raw tx: %w", err)
	}
	txHash, err := task.client.SendRawTransaction(context.Background(), rawTx)
	if err != nil {
		return fmt.Errorf("eraupdaterate send raw tx: %w", err)
	}

	logrus.Infof("EraUpdateRate send tx hash: %s, pipelineActive: %d, eraSnapshotActive: %d, eraProcessActive: %d, rate(old): %d",
		txHash, stakeManager.Active, stakeManager.EraProcessData.OldActive, stakeManager.EraProcessData.NewActive, stakeManager.Rate)
	if waitErr := task.waitTx(txHash); waitErr != nil {
		stakeManagerNew, err := task.client.GetStakeManager(context.Background(), task.cfg.StakeManagerAddress)
		if err != nil {
			return err
		}

		if !needUpdataRate(&stakeManagerNew.EraProcessData) {
			logrus.Infof("EraUpdateRate success, rate(new): %d", stakeManagerNew.Rate)
			return nil
		}
		return waitErr
	}
	stakeManagerNew, err := task.client.GetStakeManager(context.Background(), task.cfg.StakeManagerAddress)
	if err != nil {
		return err
	}

	logrus.Infof("EraUpdateRate success, rate(new): %d", stakeManagerNew.Rate)
	return nil
}
