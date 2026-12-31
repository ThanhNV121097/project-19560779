import { useState } from "react";
import { useContent } from "../editable";
import { useAdminNav } from "../lib/nav";
import { usePageMeta } from "../seo";
import DashboardLayout from "../components/DashboardLayout";
import DataTable from "../components/DataTable";
import TableFilters, { FilterSelect, SearchBox } from "../components/TableFilters";
import { Button, Confirm, Empty, FormDialog, Notice, RowMenu } from "../components/admin";
import { Form } from "../components/admin/Form";
import { columnsFromFields, fieldsOf, missing, titleOf } from "../components/admin/fields";
import Logo from "../components/Logo";
import { ApiError } from "../lib/account-sign-up-sign-in-and-manager-driver-roles";
import { removeAccount, refusal, saveAccount, useTeam, type TeamAccount } from "../lib/team";
import { useTableQuery } from "../lib/table";

const SPECS = fieldsOf("accounts").filter((f) => f.key !== "updated_at");

/** Who signs in, and as what. Accounts are made on the sign-up page; the manager sets the role here. */
export default function Team() {
  usePageMeta("pages.team.title", "pages.team.description");
  const words = useContent<Record<string, string>>("pages.team");
  const roles = useContent<Record<string, string>>("board.roles");
  const nav = useAdminNav();
  const t = useTableQuery({ size: 20 });
  const { items, total, pages, loading, error, reload } = useTeam({
    page: t.page, size: t.size, sort: t.sort, q: t.q, role: t.get("role"),
  });
  const [editing, setEditing] = useState<TeamAccount | null>(null);
  const [confirming, setConfirming] = useState<TeamAccount | null>(null);
  const [failed, setFailed] = useState("");
  const page = Math.min(t.page, pages);

  return (
    <DashboardLayout title={words.heading} nav={nav} brand={<Logo />}>
      {(failed || error) && <Notice tone="alert" onClose={() => setFailed("")}>{failed || error}</Notice>}
      <TableFilters onClear={t.filtering ? t.clear : undefined}>
        <SearchBox value={t.q} onChange={t.setQ} placeholder={words.search} />
        <FilterSelect
          label={words.role}
          value={t.get("role")}
          onChange={(v) => t.set("role", v)}
          options={[["manager", roles.manager], ["driver", roles.driver]]}
        />
      </TableFilters>

      <DataTable<TeamAccount>
        columns={columnsFromFields(SPECS)}
        rows={items}
        rowKey={(r) => r.id}
        total={total}
        page={page}
        pages={pages}
        size={t.size}
        sort={t.sort}
        onSort={t.toggleSort}
        onPage={t.setPage}
        onSize={t.setSize}
        loading={loading}
        caption={words.heading}
        actions={(row) => (
          <RowMenu
            items={[
              { label: "Edit", onClick: () => setEditing(row) },
              { label: "Delete", onClick: () => setConfirming(row), danger: true },
            ]}
          />
        )}
        empty={
          <Empty
            title={t.filtering ? "Nothing matches those filters" : "Nothing here yet"}
            note={t.filtering ? "Clear a filter to see more." : undefined}
            action={t.filtering ? <Button onClick={t.clear}>Clear filters</Button> : undefined}
          />
        }
      />

      <EditDialog key={editing?.id ?? "closed"} account={editing} heading={words.heading}
        onClose={() => setEditing(null)} onSaved={reload} />

      <Confirm
        open={confirming !== null}
        onClose={() => setConfirming(null)}
        onConfirm={() => {
          if (!confirming) return;
          setFailed("");
          removeAccount(confirming.id).then(reload).catch((e: unknown) => setFailed(refusal(e)));
        }}
        title={confirming ? `Delete ${titleOf(confirming)}?` : ""}
      />
    </DashboardLayout>
  );
}

/** Its own component so what was typed, and what the server refused, belongs to one account. */
function EditDialog({ account, heading, onClose, onSaved }: {
  account: TeamAccount | null;
  heading: string;
  onClose: () => void;
  onSaved: () => void;
}) {
  const [values, setValues] = useState<Record<string, unknown>>(() => ({ ...(account ?? {}) }));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [failed, setFailed] = useState("");
  const [saving, setSaving] = useState(false);

  async function save() {
    if (!account) return;
    const bad = missing(SPECS, values);
    if (Object.keys(bad).length > 0) {
      setErrors(bad);
      return;
    }
    setSaving(true);
    setFailed("");
    try {
      await saveAccount(account.id, {
        name: String(values.name ?? ""),
        email: String(values.email ?? ""),
        role: String(values.role ?? ""),
      });
      onSaved();
      onClose();
    } catch (e) {
      if (e instanceof ApiError && e.status === 422 && SPECS.some((f) => f.key === e.field)) {
        setErrors({ [e.field]: e.reason || e.message });
      } else {
        setErrors({});
        setFailed(refusal(e));
      }
    } finally {
      setSaving(false);
    }
  }

  return (
    <FormDialog
      open={account !== null}
      onClose={onClose}
      title={`Edit ${titleOf(account ?? undefined)}`}
      description="Changes take effect on the person's next request."
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button kind="primary" onClick={() => void save()} disabled={saving}>Save changes</Button>
        </>
      }
    >
      {failed && <Notice tone="alert" onClose={() => setFailed("")}>{failed}</Notice>}
      <span className="sr-only">{heading}</span>
      <Form fields={SPECS} values={values} errors={errors} columns={1}
        onChange={(key, v) => setValues((cur) => ({ ...cur, [key]: v }))} />
    </FormDialog>
  );
}
