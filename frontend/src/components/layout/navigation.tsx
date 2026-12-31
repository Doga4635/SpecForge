import {
  FileJson,
  Folder,
  LayoutDashboard,
  ListChecks,
  PlayCircle,
  ChartNoAxesColumn,
  Settings2,
  Layers,
} from "lucide-react";
import Link from "next/link";

const planned = [
  { name: "Projects", icon: Folder },
  { name: "Specifications", icon: FileJson },
  { name: "Test Cases", icon: ListChecks },
  { name: "Test Runs", icon: PlayCircle },
  { name: "Reports", icon: ChartNoAxesColumn },
  { name: "Settings", icon: Settings2 },
];

export function Navigation({ onNavigate }: { onNavigate?: () => void }) {
  return (
    <>
      <div className="flex h-17 items-center gap-2.5 px-6 text-xl font-semibold tracking-tight group-data-[collapsed=true]:justify-center group-data-[collapsed=true]:px-0">
        <Layers className="size-7 shrink-0 text-highlight" strokeWidth={2.5} aria-hidden="true" />
        <span className="group-data-[collapsed=true]:sr-only">SpecForge</span>
      </div>
      <nav className="px-3 pt-6 text-sm font-medium" aria-label="Workspace">
        <Link
          aria-current="page"
          href="/"
          onClick={onNavigate}
          title="Overview"
          className="flex min-h-11 items-center gap-3 rounded-lg bg-sidebar-accent px-3.5 text-highlight hover:underline group-data-[collapsed=true]:justify-center"
        >
          <LayoutDashboard className="size-[18px] shrink-0" aria-hidden="true" />
          <span className="group-data-[collapsed=true]:sr-only">Overview</span>
        </Link>
        <div className="mt-8 mb-3 flex items-center gap-3 px-3.5 font-mono text-xs tracking-widest text-muted-foreground uppercase group-data-[collapsed=true]:justify-center group-data-[collapsed=true]:px-0">
          <span className="group-data-[collapsed=true]:text-[10px] group-data-[collapsed=true]:tracking-normal">
            Planned
          </span>
          <span className="h-px flex-1 bg-sidebar-border group-data-[collapsed=true]:hidden" />
        </div>
        <ul className="space-y-1">
          {planned.map(({ name, icon: Icon }) => (
            <li
              key={name}
              title={name + " (planned)"}
              className="flex min-h-11 items-center gap-3 px-3.5 text-muted-foreground group-data-[collapsed=true]:justify-center"
            >
              <Icon className="size-[18px] shrink-0" aria-hidden="true" />
              <span className="group-data-[collapsed=true]:sr-only">
                {name}
                <span className="sr-only"> (planned)</span>
              </span>
            </li>
          ))}
        </ul>
      </nav>
    </>
  );
}
