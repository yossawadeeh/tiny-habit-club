export interface PagePlaceholderProps {
  title: string;
  task: string;
}

/** Temporary body for routes whose screen is built in a later task. */
export function PagePlaceholder({ title, task }: PagePlaceholderProps) {
  return (
    <section className="flex flex-col gap-2 rounded-card border-[1.5px] border-dashed border-line bg-card p-6">
      <h1 className="m-0 text-2xl font-extrabold">{title}</h1>
      <p className="m-0 text-muted">หน้านี้จะทำใน Task {task}</p>
    </section>
  );
}
