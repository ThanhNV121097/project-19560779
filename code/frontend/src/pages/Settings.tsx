import { useContent } from "../editable";
import { saveRecord, useRecord, type Row } from "../data";
import { useAdminNav } from "../lib/nav";
import { usePageMeta } from "../seo";
import SettingsPage from "../components/admin/SettingsPage";
import Logo from "../components/Logo";

/** The late rule, and where orders come from. */
export default function Settings() {
  usePageMeta("pages.settings.title", "pages.settings.description");
  const words = useContent<Record<string, string>>("pages.settings");
  const nav = useAdminNav();
  const { item } = useRecord("settings", "rules");
  return (
    <SettingsPage
      // The form keeps what it started with, so it starts again once the record is in.
      key={item ? "ready" : "loading"}
      title={words.heading}
      nav={nav}
      brand={<Logo />}
      values={item ?? {}}
      onSave={(values) => saveRecord("settings", {
        id: "rules",
        graceMinutes: Number(values.graceMinutes),
        dayCutoff: values.dayCutoff,
        orderIntake: values.orderIntake ?? "",
      } as Row)}
      groups={[
        {
          title: words.lateGroup,
          description: words.lateNote,
          fields: [
            { key: "graceMinutes", label: words.grace, type: "number", required: true },
            { key: "dayCutoff", label: words.cutoff, type: "time", required: true, max: 5 },
          ],
        },
        { title: words.intakeGroup, fields: [{ key: "orderIntake", label: words.intake, type: "text", max: 80, hint: words.intakeHint }] },
      ]}
    />
  );
}
