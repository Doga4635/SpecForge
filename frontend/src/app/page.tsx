import { FileJson, Workflow, ListChecks } from "lucide-react";
import { ContractIllustration } from "./contract-illustration";

const steps = [
  {
    title: "Import a spec",
    icon: FileJson,
    description: "Load an OpenAPI 3.0.x definition from a JSON or YAML file.",
  },
  {
    title: "Generate tests",
    icon: Workflow,
    description: "Create repeatable tests for valid inputs, invalid inputs and boundary values.",
  },
  {
    title: "Validate responses",
    icon: ListChecks,
    description: "Run tests against an approved API and review contract violations.",
  },
];

export default function Overview() {
  return (
    <>
      <h1 className="text-3xl font-semibold tracking-tight">Overview</h1>
      <p className="mt-2 text-base text-muted-foreground">
        Your workspace for API contract testing and quality analysis.
      </p>

      <section className="relative isolate mt-8 grid overflow-hidden rounded-xl border bg-card text-card-foreground sm:grid-cols-[1.2fr_1fr]">
        <div className="self-center p-6 sm:pr-0 sm:pl-8 lg:py-11 xl:pl-11">
          <span className="inline-flex items-center gap-2 rounded-full border border-highlight/25 bg-sidebar-accent px-3 py-1 text-xs font-medium text-highlight">
            <span className="size-1.5 rounded-full bg-current" />
            In development
          </span>
          <h2 className="mt-5 text-2xl font-semibold tracking-tight xl:text-[1.75rem]">
            Welcome to SpecForge
          </h2>
          <p className="mt-3 max-w-md text-[15px] leading-6 text-muted-foreground">
            This preview shows how SpecForge will turn OpenAPI specifications into repeatable
            contract tests. API testing isn’t available yet.
          </p>
        </div>
        <ContractIllustration />
      </section>

      <section className="mt-10" aria-labelledby="workflow">
        <h2 id="workflow" className="text-lg font-semibold tracking-tight">
          Planned workflow
        </h2>
        <ol className="mt-4 grid gap-4 sm:grid-cols-3">
          {steps.map(({ title, icon: Icon, description }, index) => (
            <li key={title} className="rounded-xl border bg-card p-5 text-card-foreground xl:p-6">
              <div className="flex items-center justify-between">
                <span className="grid size-10 place-items-center rounded-lg bg-secondary text-highlight">
                  <Icon className="size-5" aria-hidden="true" />
                </span>
                <span className="font-mono text-xs text-muted-foreground">0{index + 1}</span>
              </div>
              <h3 className="mt-5 font-semibold">{title}</h3>
              <p className="mt-2 text-sm leading-relaxed text-muted-foreground">{description}</p>
            </li>
          ))}
        </ol>
      </section>
    </>
  );
}
