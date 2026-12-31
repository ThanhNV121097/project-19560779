import { useContent } from "../editable";
import { useAdminNav } from "../lib/nav";
import { usePageMeta } from "../seo";
import ListPage from "../components/admin/ListPage";
import { fieldsOf } from "../components/admin/fields";
import Logo from "../components/Logo";

/** Who signs in, and as what. Accounts are made on the sign-up page; the manager sets the role here. */
export default function Team() {
  usePageMeta("pages.team.title", "pages.team.description");
  const words = useContent<Record<string, string>>("pages.team");
  const roles = useContent<Record<string, string>>("board.roles");
  const nav = useAdminNav();
  return (
    <ListPage
      collection="accounts"
      title={words.heading}
      nav={nav}
      brand={<Logo />}
      add={false}
      fields={fieldsOf("accounts").filter((f) => f.key !== "updated_at")}
      searchPlaceholder={words.search}
      filters={[{ key: "role", label: words.role, options: [["manager", roles.manager], ["driver", roles.driver]] }]}
    />
  );
}
