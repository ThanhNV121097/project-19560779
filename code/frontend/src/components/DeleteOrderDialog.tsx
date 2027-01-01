import { useState } from "react";
import { useContent } from "../editable";
import type { Row } from "../data";
import { deleteOrder, failureText } from "../lib/order-record";
import type { Order } from "../lib/orders";
import { Button, FormDialog, Notice } from "./admin";

/** "Delete #1042?" — the same question on the list and on the order's page. It stays open until the server has answered. */
export default function DeleteOrderDialog({ row, onClose, onDone }: {
  row: Row;
  onClose: () => void;
  onDone: () => void;
}) {
  const words = useContent<Record<string, string>>("pages.order");
  const [sending, setSending] = useState(false);
  const [failed, setFailed] = useState("");

  async function confirm() {
    if (sending) return;
    setSending(true);
    setFailed("");
    try {
      await deleteOrder(row as unknown as Order);
    } catch (e) {
      setFailed(failureText(e, words.failed));
      setSending(false);
      return;
    }
    onDone();
  }

  return (
    <FormDialog open onClose={() => { if (!sending) onClose(); }} title={`${words.delete} ${String(row.code)}?`} description={words.deleteNote}
      footer={(
        <>
          <Button type="button" icon="close" disabled={sending} onClick={onClose}>{words.cancel}</Button>
          <Button kind="danger" icon="remove" data-testid="confirm-delete" disabled={sending} onClick={() => void confirm()}>
            {sending ? words.deleting : words.delete}
          </Button>
        </>
      )}>
      {failed && <div className="mb-3"><Notice tone="alert">{failed}</Notice></div>}
      <p className="break-words text-sm text-ink-soft">{String(row.customer)}, {String(row.address)}</p>
    </FormDialog>
  );
}
