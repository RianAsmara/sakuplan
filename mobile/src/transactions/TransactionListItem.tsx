import { useState } from "react";
import { XStack, YStack } from "tamagui";
import type { components } from "../api/client";
import { ApiError, OUTCOME_UNKNOWN } from "../api/errors";
import { CategoryIcon } from "../categories/CategoryIcon";
import {
  Amount,
  Body,
  ButtonLabel,
  LedgerRow,
  Meta,
  PrimaryButton,
  SecondaryButton,
} from "../components/primitives";
import { ErrorBanner } from "../components/ErrorBanner";
import { TextField } from "../components/TextField";
import { UnclearOutcome } from "../components/UnclearOutcome";
import { formatDateID } from "../format/date";
import { TransactionsIcon } from "../icons/src";
import {
  balanceEffect,
  formatSignedRupiah,
  transactionTitle,
  transactionTypeMeta,
} from "./transactionDisplay";
import { useReverseTransaction } from "./useReverseTransaction";

type Transaction = components["schemas"]["Transaction"];
type Category = components["schemas"]["Category"];
type Account = components["schemas"]["Account"];

interface TransactionListItemProps {
  transaction: Transaction;
  categoriesById: Map<string, Category>;
  accountsById: Map<string, Account>;
}

export function TransactionListItem({
  transaction,
  categoriesById,
  accountsById,
}: TransactionListItemProps) {
  const [showReversalForm, setShowReversalForm] = useState(false);
  const [reason, setReason] = useState("");
  const reverseTransaction = useReverseTransaction();

  const meta = transactionTypeMeta(transaction.type);
  const category = transaction.category_id
    ? categoriesById.get(transaction.category_id)
    : undefined;
  const categoryName = category?.name;
  const accountName = accountsById.get(transaction.entries[0]?.account_id)?.name;
  const metaLine = [
    formatDateID(transaction.occurred_at),
    balanceEffect(transaction),
    categoryName,
    accountName,
  ]
    .filter(Boolean)
    .join(", ");
  const canReverse =
    transaction.type !== "reversal" && !transaction.reversed_by_id;
  const isConflict =
    reverseTransaction.error instanceof ApiError &&
    reverseTransaction.error.status === 409;

  return (
    <YStack>
      <LedgerRow
        pv={14}
        gap="$3"
        pressStyle={canReverse ? { opacity: 0.6 } : undefined}
        onPress={canReverse ? () => setShowReversalForm((v) => !v) : undefined}
        accessibilityRole={canReverse ? "button" : undefined}
        accessibilityHint={canReverse ? "Membuka pilihan pembatalan" : undefined}
      >
        <YStack width={24}>
          {category ? <CategoryIcon icon={category.icon} size={24} /> : <TransactionsIcon size={24} />}
        </YStack>
        <YStack flex={1} gap="$0.5">
          <Body>{transactionTitle(transaction)}</Body>
          <Meta>{transaction.reversed_by_id ? `${metaLine}, dibatalkan` : metaLine}</Meta>
        </YStack>
        <Amount
          color={transaction.reversed_by_id ? "$kulit" : meta.color}
          textDecorationLine={transaction.reversed_by_id ? "line-through" : "none"}
        >
          {formatSignedRupiah(transaction)}
        </Amount>
      </LedgerRow>

      {canReverse && reverseTransaction.unclear && !isConflict ? (
        <YStack paddingBottom="$4">
          <UnclearOutcome
            onRetry={() => reverseTransaction.retry()}
            retrying={reverseTransaction.isPending}
            onLeave={() => {
              reverseTransaction.giveUp();
              setShowReversalForm(false);
            }}
          >
            {OUTCOME_UNKNOWN}
          </UnclearOutcome>
        </YStack>
      ) : canReverse && showReversalForm ? (
        <YStack gap="$3" paddingBottom="$4">
          <TextField
            placeholder="Alasan pembatalan"
            accessibilityLabel="Alasan pembatalan"
            value={reason}
            onChangeText={setReason}
          />
          {isConflict ? (
            <ErrorBanner>Transaksi ini sudah pernah dibatalkan.</ErrorBanner>
          ) : reverseTransaction.isError ? (
            <ErrorBanner>Transaksi belum dibatalkan. Coba lagi.</ErrorBanner>
          ) : null}
          <XStack gap="$2">
            <PrimaryButton
              flex={1}
              backgroundColor="$peringatan"
              disabled={
                reason.trim().length === 0 || reverseTransaction.isPending
              }
              opacity={reason.trim().length === 0 ? 0.5 : 1}
              onPress={() =>
                reverseTransaction.mutate({
                  id: transaction.id,
                  reason: reason.trim(),
                })
              }
            >
              <ButtonLabel color="$putih">
                {reverseTransaction.isPending
                  ? "Membatalkan..."
                  : "Batalkan transaksi"}
              </ButtonLabel>
            </PrimaryButton>
            <SecondaryButton flex={1} onPress={() => setShowReversalForm(false)}>
              <ButtonLabel color="$terjagaTua">Tutup</ButtonLabel>
            </SecondaryButton>
          </XStack>
        </YStack>
      ) : null}
    </YStack>
  );
}
