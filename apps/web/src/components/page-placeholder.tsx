export interface PagePlaceholderProps {
  title: string;
  issue: string;
}

/** Temporary body for routes whose screen is built in a later issue. */
export function PagePlaceholder({ title, issue }: PagePlaceholderProps) {
  return (
    <section className="flex flex-col gap-2 rounded-card border-[1.5px] border-dashed border-line bg-card p-6">
      <h1 className="m-0 text-2xl font-extrabold">{title}</h1>
      <p className="m-0 text-muted">หน้านี้จะทำใน issue {issue}</p>
    </section>
  );
}
