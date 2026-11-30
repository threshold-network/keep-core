package tbtcpg

import (
	"math/big"
	"time"

	"github.com/keep-network/keep-core/pkg/bitcoin"
	"github.com/keep-network/keep-core/pkg/chain"

	"github.com/keep-network/keep-core/pkg/tbtc"
)

// Chain represents the interface that the wallet maintainer module expects
// to interact with the anchoring blockchain on.
type Chain interface {
	tbtc.BridgeChain

	// PastNewWalletRegisteredEvents fetches past new wallet registered events
	// according to the provided filter or unfiltered if the filter is nil. Returned
	// events are sorted by the block number in the ascending order, i.e. the
	// latest event is at the end of the slice.
	PastNewWalletRegisteredEvents(
		filter *tbtc.NewWalletRegisteredEventFilter,
	) ([]*tbtc.NewWalletRegisteredEvent, error)

	// GetLiveWalletsCount gets the current count of live wallets.
	GetLiveWalletsCount() (uint32, error)

	// BuildDepositKey calculates a deposit key for the given funding transaction
	// which is a unique identifier for a deposit on-chain.
	BuildDepositKey(fundingTxHash bitcoin.Hash, fundingOutputIndex uint32) *big.Int

	// GetDepositParameters gets the current value of parameters relevant
	// for the depositing process.
	GetDepositParameters() (tbtc.DepositParameters, error)

	// PastRedemptionRequestedEvents fetches past redemption requested events according
	// to the provided filter or unfiltered if the filter is nil. Returned
	// events are sorted by the block number in the ascending order, i.e. the
	// latest event is at the end of the slice.
	PastRedemptionRequestedEvents(
		filter *tbtc.RedemptionRequestedEventFilter,
	) ([]*tbtc.RedemptionRequestedEvent, error)

	// BuildRedemptionKey calculates a redemption key for the given redemption
	// request which is an identifier for a redemption at the given time
	// on-chain.
	BuildRedemptionKey(
		walletPublicKeyHash [20]byte,
		redeemerOutputScript bitcoin.Script,
	) (*big.Int, error)

	// GetRedemptionParameters gets the current value of parameters relevant
	// for the redemption process.
	GetRedemptionParameters() (tbtc.RedemptionParameters, error)

	// GetRedemptionMaxSize gets the maximum number of redemption requests that
	// can be a part of a redemption sweep proposal.
	GetRedemptionMaxSize() (uint16, error)

	// GetRedemptionRequestMinAge get the  minimum time that must elapse since
	// the redemption request creation before a request becomes eligible for
	// a processing.
	GetRedemptionRequestMinAge() (uint32, error)

	// ValidateDepositSweepProposal validates the given deposit sweep proposal
	// against the chain. It requires some additional data about the deposits
	// that must be fetched externally. Returns an error if the proposal is
	// not valid or nil otherwise.
	ValidateDepositSweepProposal(
		walletPublicKeyHash [20]byte,
		proposal *tbtc.DepositSweepProposal,
		depositsExtraInfo []struct {
			*tbtc.Deposit
			FundingTx *bitcoin.Transaction
		},
	) error

	// ValidateRedemptionProposal validates the given redemption proposal
	// against the chain. Returns an error if the proposal is not valid or
	// nil otherwise.
	ValidateRedemptionProposal(
		walletPublicKeyHash [20]byte,
		proposal *tbtc.RedemptionProposal,
	) error

	// GetDepositSweepMaxSize gets the maximum number of deposits that can
	// be part of a deposit sweep proposal.
	GetDepositSweepMaxSize() (uint16, error)

	BlockCounter() (chain.BlockCounter, error)

	AverageBlockTime() time.Duration

	// GetOperatorID returns the operator ID for the given operator address.
	GetOperatorID(operatorAddress chain.Address) (chain.OperatorID, error)

	// ValidateHeartbeatProposal validates the given heartbeat proposal
	// against the chain. Returns an error if the proposal is not valid or
	// nil otherwise.
	ValidateHeartbeatProposal(
		walletPublicKeyHash [20]byte,
		proposal *tbtc.HeartbeatProposal,
	) error

	// PastMovingFundsCommitmentSubmittedEvents fetches past moving funds
	// commitment submitted events according to the provided filter or
	// unfiltered if the filter is nil. Returned events are sorted by the block
	// number in the ascending order, i.e. the latest event is at the end of the
	// slice.
	PastMovingFundsCommitmentSubmittedEvents(
		filter *tbtc.MovingFundsCommitmentSubmittedEventFilter,
	) ([]*tbtc.MovingFundsCommitmentSubmittedEvent, error)

	// PastMovingFundsCompletedEvents fetches past moving funds completed events
	// according to the provided filter or unfiltered if the filter is nil.
	// Returned events are sorted by the block number in the ascending order,
	// i.e. the latest event is at the end of the slice.
	PastMovingFundsCompletedEvents(
		filter *tbtc.MovingFundsCompletedEventFilter,
	) ([]*tbtc.MovingFundsCompletedEvent, error)

	// ValidateMovingFundsProposal validates the given moving funds proposal
	// against the chain. Returns an error if the proposal is not valid or
	// nil otherwise.
	ValidateMovingFundsProposal(
		walletPublicKeyHash [20]byte,
		mainUTXO *bitcoin.UnspentTransactionOutput,
		proposal *tbtc.MovingFundsProposal,
	) error

	// SubmitMovingFundsCommitment submits the moving funds target wallets
	// commitment.
	SubmitMovingFundsCommitment(
		walletPublicKeyHash [20]byte,
		walletMainUTXO bitcoin.UnspentTransactionOutput,
		walletMembersIDs []uint32,
		walletMemberIndex uint32,
		targetWallets [][20]byte,
	) error

	// ValidateMovedFundsSweepProposal validates the given moved funds sweep
	// proposal against the chain. Returns an error if the proposal is not valid
	// or nil otherwise.
	ValidateMovedFundsSweepProposal(
		walletPublicKeyHash [20]byte,
		proposal *tbtc.MovedFundsSweepProposal,
	) error

	// ComputeMovingFundsCommitmentHash computes the moving funds commitment hash
	// from the provided public key hashes of target wallets.
	ComputeMovingFundsCommitmentHash(targetWallets [][20]byte) [32]byte

	// GetRedemptionDelay returns the processing delay for the given redemption.
	GetRedemptionDelay(
		walletPublicKeyHash [20]byte,
		redeemerOutputScript bitcoin.Script,
	) (time.Duration, error)

	// GetDepositMinAge get the minimum time that must elapse since
	// the deposit reveal before a deposit becomes eligible for
	// a processing.
	GetDepositMinAge() (uint32, error)

	// ValidateReservationAnchorProposal validates the given reservation
	// anchor proposal against the chain. Returns an error if the proposal
	// is not valid or nil otherwise.
	ValidateReservationAnchorProposal(
		walletPublicKeyHash [20]byte,
		proposal *tbtc.ReservationAnchorProposal,
		depositExtraInfo struct {
			*tbtc.Deposit
			FundingTx *bitcoin.Transaction
		},
	) error

	// ValidateReservationReanchorProposal validates the given reservation
	// re-anchor proposal against the chain. Returns an error if the
	// proposal is not valid or nil otherwise.
	ValidateReservationReanchorProposal(
		sourceWalletPublicKeyHash [20]byte,
		proposal *tbtc.ReservationReanchorProposal,
	) error

	// RequestReservationReanchor requests a reservation re-anchor action
	// generation for the given reservation, targeting the given wallet.
	//
	// walletMembersIDs and walletMemberIndex carry the caller's source-wallet
	// member proof: the source wallet signing group's member IDs and this
	// operator's 1-based position within them. A non-empty proof that
	// validates exempts the request from the target's third-party re-anchor
	// hold cap; an empty proof is a plain third-party request subject to it.
	RequestReservationReanchor(
		reservationKey *big.Int,
		targetWalletPublicKeyHash [20]byte,
		walletMembersIDs []uint32,
		walletMemberIndex uint32,
	) error

	// NotifyMovingFundsBelowDust notifies the Bridge that the given wallet's
	// main UTXO has fallen below the moving funds dust threshold, ending
	// the moving funds process and starting wallet closing immediately.
	// mainUtxo may be nil when the wallet has no main UTXO at all; the
	// Bridge only uses it to verify the on-chain balance it already holds
	// for the wallet, so it is ignored in that case.
	NotifyMovingFundsBelowDust(
		walletPublicKeyHash [20]byte,
		mainUtxo *bitcoin.UnspentTransactionOutput,
	) error

	// GetReservation returns the on-chain reservation record. An absent key is represented by ReservationStateUnknown; errors report chain-call or conversion failures.
	GetReservation(reservationKey *big.Int) (*tbtc.Reservation, error)

	// GetReservationAction returns the nonce-bound on-chain action record. An absent generation is represented by ReservationActionStateUnknown; errors report chain-call or conversion failures.
	GetReservationAction(
		reservationKey *big.Int,
		requestNonce uint64,
	) (*tbtc.ReservationAction, error)

	// ReservationParameters gets the current on-chain values of the Bridge
	// reservation parameters.
	ReservationParameters() (*tbtc.ReservationParameters, error)

	// ReservationCaps returns the cap parameters that gate reservation
	// acceptance: the maximum aggregate satoshi amount a single wallet may
	// custody across all of its reservations, and the maximum satoshi
	// amount any single reservation may anchor.
	ReservationCaps() (maxReservationsAmountPerWallet uint64, reservationMaxSingleAmount uint64, err error)

	// WalletReservationsAmount returns the aggregate satoshi amount
	// currently anchored by the given wallet across all of its
	// reservations.
	WalletReservationsAmount(walletPublicKeyHash [20]byte) (uint64, error)

	// WalletReservationsCount returns the number of reservations currently
	// custodied by the given wallet.
	WalletReservationsCount(walletPublicKeyHash [20]byte) (uint32, error)

	// WalletReservations returns the reservation keys for all reservations
	// currently custodied by the given wallet.
	WalletReservations(walletPublicKeyHash [20]byte) ([]*big.Int, error)

	// ActiveReservationsCount returns the current count of active
	// reservations across all wallets and the cap on that count.
	ActiveReservationsCount() (count uint32, maxActive uint32, err error)

	// ReservationVaultFeeDebtSat returns the given ReservationVault's
	// outstanding in-kind fee debt in satoshi, read from the vault's
	// inKindFeeDebtSat view. The caller passes the vault address it
	// already read from ReservationParameters. If the address is
	// zero (vault not configured), it returns zero with a nil
	// error: the skip sentinel the metric side consumes, not an
	// error.
	ReservationVaultFeeDebtSat(reservationVault chain.Address) (uint64, error)

	// ReservationVaultFeeReserveTbtcBaseUnits returns the given
	// ReservationVault's TBTC fee-reserve balance in TBTC base
	// units: TBTC is a 1e18 base-unit token, so the returned value
	// is whole TBTC x 1e18. The value can exceed uint64 range, so
	// it is returned as *big.Int. The caller passes the vault
	// address it already read from ReservationParameters. If the
	// address is zero (vault not configured), it returns zero with
	// a nil error: the skip sentinel the metric side consumes, not
	// an error.
	ReservationVaultFeeReserveTbtcBaseUnits(
		reservationVault chain.Address,
	) (*big.Int, error)

	// IsReservedDeposit returns true if the given deposit was revealed
	// with the reservation vault address and is therefore a reservation
	// rather than a default deposit. On a Bridge that provably predates the
	// reservation upgrade, where no deposit can be reserved, it returns
	// false with a nil error.
	IsReservedDeposit(depositKey *big.Int) (bool, error)

	// ReservationsVaultTrusted reports whether the Bridge trusts the
	// reservation vault configured in the reservation parameters, i.e.
	// whether reservations are live on-chain. The sweep paths use it to
	// refuse a sweep while reservations are live on-chain but not active in
	// this client (see tbtc.ReservationsSweepGate). A Bridge deployed
	// before the reservation upgrade cannot answer it.
	ReservationsVaultTrusted() (bool, error)

	// PastReservationAcceptanceRequestedEvents fetches past
	// ReservationAcceptanceRequested events according to the provided
	// filter or unfiltered if the filter is nil. Returned events are sorted
	// by the block number in the ascending order.
	PastReservationAcceptanceRequestedEvents(
		filter *tbtc.ReservationAcceptanceRequestedEventFilter,
	) ([]*tbtc.ReservationAcceptanceRequestedEvent, error)

	// PastReservationReanchorRequestedEvents fetches past
	// ReservationReanchorRequested events according to the provided
	// filter or unfiltered if the filter is nil. Returned events are
	// sorted by the block number in the ascending order.
	PastReservationReanchorRequestedEvents(
		filter *tbtc.ReservationReanchorRequestedEventFilter,
	) ([]*tbtc.ReservationReanchorRequestedEvent, error)
}
