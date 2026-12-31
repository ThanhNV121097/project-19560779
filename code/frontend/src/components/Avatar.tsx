const TONES = ["bg-accent-soft", "bg-sun-soft", "bg-mint-soft", "bg-circle"];
const SIZES = { sm: "size-6 text-[length:0.625rem]", md: "size-8 text-[length:var(--size-small)]", lg: "size-11 text-sm" };

/** A person as their initials: no stock face stands for a named driver. */
export default function Avatar({ name, size = "md" }: { name: string; size?: keyof typeof SIZES }) {
  const initials = name.split(/\s+/).filter(Boolean).slice(0, 2).map((w) => w[0]).join("").toUpperCase();
  const tone = TONES[[...name].reduce((sum, c) => sum + c.charCodeAt(0), 0) % TONES.length];
  return (
    <span aria-hidden="true" className={`inline-flex shrink-0 items-center justify-center rounded-full font-semibold text-ink ${tone} ${SIZES[size]}`}>
      {initials}
    </span>
  );
}
