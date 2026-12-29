import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import {
  ArrowRight,
  BookOpen,
  Dices,
  Globe2,
  LoaderCircle,
  Plus,
  Sparkles,
  Users,
} from "lucide-react";
import { type FormEvent, useEffect, useState } from "react";
import { toast } from "sonner";
import { Brand } from "@/components/Brand";
import { HowToPlayModal } from "@/components/HowToPlayModal";
import { api, errorMessage, validateDisplayName } from "@/lib/api";
import { cn } from "@/lib/cn";
import { formatCode, normalizeCode } from "@/lib/game";
import { BoardCanvas } from "@/three/LazyBoardCanvas";

const FEATURES = [
  { icon: Dices, label: "A handcrafted 3D tabletop" },
  { icon: Users, label: "3–4 friends, one invite code" },
  { icon: Globe2, label: "Phones, tablets & laptops" },
];

/** Landing page with an auto-rotating island diorama behind the sign-up card. */
export function LandingPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [name, setName] = useState("");
  const [code, setCode] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [codeError, setCodeError] = useState<string | null>(null);
  const [busy, setBusy] = useState<"create" | "join" | null>(null);
  const [rulesOpen, setRulesOpen] = useState(false);

  const sessionQuery = useQuery({ queryKey: ["session"], queryFn: api.getSession });
  const boardQuery = useQuery({
    queryKey: ["sample-board"],
    queryFn: api.sampleBoard,
    staleTime: Infinity,
  });

  useEffect(() => {
    const existing = sessionQuery.data;
    if (existing) setName((current) => current || existing.displayName);
  }, [sessionQuery.data]);

  const handleCodeChange = (raw: string) => {
    const normalized = normalizeCode(raw);
    setCode(
      normalized.length > 3 ? `${normalized.slice(0, 3)}-${normalized.slice(3)}` : normalized,
    );
    setCodeError(null);
  };

  const handleCreate = async () => {
    setError(null);
    const valid = validateDisplayName(name);
    if (!valid.ok) {
      setError(valid.error);
      return;
    }
    setBusy("create");
    try {
      const session = await api.setSession(valid.value);
      queryClient.setQueryData(["session"], session);
      const created = await api.createGame();
      await navigate({ to: "/game/$code", params: { code: created.code } });
    } catch (err) {
      const message = errorMessage(err);
      setError(message);
      toast.error(message);
    } finally {
      setBusy(null);
    }
  };

  const handleJoin = async () => {
    setError(null);
    setCodeError(null);
    const valid = validateDisplayName(name);
    if (!valid.ok) {
      setError(valid.error);
      return;
    }
    const normalized = normalizeCode(code);
    if (normalized.length !== 4) {
      setCodeError("Enter the 4-character code from your invite.");
      return;
    }
    setBusy("join");
    try {
      const session = await api.setSession(valid.value);
      queryClient.setQueryData(["session"], session);
      await navigate({ to: "/join/$code", params: { code: formatCode(normalized) } });
    } catch (err) {
      const message = errorMessage(err);
      setError(message);
      toast.error(message);
    } finally {
      setBusy(null);
    }
  };

  const onCreateSubmit = (event: FormEvent) => {
    event.preventDefault();
    void handleCreate();
  };

  return (
    <div className="bg-page relative min-h-dvh overflow-hidden">
      {boardQuery.data && (
        <div className="pointer-events-none absolute inset-0 lg:left-[34%]">
          <BoardCanvas board={boardQuery.data} showcase />
        </div>
      )}
      {/* Readability veils over the diorama */}
      <div className="pointer-events-none absolute inset-0 bg-[linear-gradient(90deg,rgba(8,31,35,0.97)_0%,rgba(9,35,39,0.9)_34%,rgba(9,35,39,0.35)_62%,rgba(9,35,39,0.08)_100%)]" />
      <div className="pointer-events-none absolute inset-x-0 bottom-0 h-48 bg-gradient-to-t from-sea-deep/90 to-transparent" />
      <div className="pointer-events-none absolute inset-x-0 top-0 h-28 bg-gradient-to-b from-sea-deep/70 to-transparent" />

      <div className="relative z-10 flex min-h-dvh flex-col">
        <header className="flex items-center justify-between px-5 py-5 sm:px-8 lg:px-12">
          <Link to="/" aria-label="Unsettled Settlers home" className="rounded-xl">
            <Brand />
          </Link>
          <button
            type="button"
            className="btn btn-secondary text-sm"
            onClick={() => setRulesOpen(true)}
          >
            <BookOpen className="h-4 w-4" />
            How to play
          </button>
        </header>

        <main className="mx-auto grid w-full max-w-[1520px] flex-1 items-center gap-10 px-5 pb-10 sm:px-8 lg:grid-cols-[minmax(0,600px)_1fr] lg:px-12">
          <div className="max-w-[600px]">
            <div className="animate-slide-up">
              <span className="chip border-gold/30 bg-gold/15 text-gold">
                <Sparkles className="h-3.5 w-3.5" />
                An island tabletop, rebuilt in 3D
              </span>
              <h1 className="text-balance mt-5 text-[2.9rem] font-black leading-[0.93] tracking-[-0.045em] text-cream sm:text-6xl xl:text-[4.35rem]">
                Claim your corner
                <br />
                of the <span className="text-gold">island.</span>
              </h1>
              <p className="mt-5 max-w-[33rem] text-balance text-[1.02rem] font-medium leading-relaxed text-parchment/80 sm:text-lg">
                Roll the dice, haggle over sheep, and settle a tiny handcrafted world. Open a table,
                share one code, and play from any device — no signup, no app store.
              </p>
              <div className="mt-5 flex flex-wrap gap-x-5 gap-y-2.5">
                {FEATURES.map(({ icon: Icon, label }) => (
                  <span
                    key={label}
                    className="inline-flex items-center gap-2 text-[0.82rem] font-bold text-parchment/75"
                  >
                    <span className="grid h-7 w-7 place-items-center rounded-full bg-white/8 text-gold ring-1 ring-white/10">
                      <Icon className="h-3.5 w-3.5" />
                    </span>
                    {label}
                  </span>
                ))}
              </div>
            </div>

            <form
              onSubmit={onCreateSubmit}
              className="panel-paper animate-slide-up mt-7 max-w-[530px] rounded-[2rem] p-5 [animation-delay:80ms] sm:p-6"
              style={{ animationFillMode: "both" }}
            >
              <div className="flex items-center justify-between gap-3">
                <label
                  htmlFor="landing-name"
                  className="text-[0.72rem] font-extrabold uppercase tracking-[0.14em] text-ink-soft"
                >
                  Your name
                </label>
                {sessionQuery.data && (
                  <span className="chip chip-paper text-[0.63rem]">
                    Welcome back, {sessionQuery.data.displayName}
                  </span>
                )}
              </div>
              <div className="mt-1.5 flex flex-col gap-2.5 sm:flex-row">
                <input
                  id="landing-name"
                  name="name"
                  className="field min-w-0 flex-1"
                  placeholder="e.g. Maya"
                  value={name}
                  onChange={(event) => {
                    setName(event.target.value);
                    setError(null);
                  }}
                  maxLength={24}
                  autoComplete="nickname"
                  autoCapitalize="words"
                  spellCheck={false}
                  aria-invalid={error ? true : undefined}
                  aria-describedby={error ? "landing-error" : undefined}
                />
                <button
                  type="submit"
                  className="btn btn-primary shrink-0 whitespace-nowrap px-5"
                  disabled={busy !== null}
                >
                  {busy === "create" ? (
                    <LoaderCircle className="h-4 w-4 animate-spin" />
                  ) : (
                    <Plus className="h-4 w-4" />
                  )}
                  {busy === "create" ? "Opening…" : "Create a table"}
                </button>
              </div>
              {error && (
                <p
                  id="landing-error"
                  role="alert"
                  className="mt-2 text-sm font-bold text-coral-deep"
                >
                  {error}
                </p>
              )}

              <div className="my-5 flex items-center gap-3">
                <span className="h-px flex-1 bg-ink/10" />
                <span className="text-[0.68rem] font-extrabold uppercase tracking-[0.15em] text-ink-faint">
                  or join a friend's table
                </span>
                <span className="h-px flex-1 bg-ink/10" />
              </div>

              <label
                htmlFor="landing-code"
                className="text-[0.72rem] font-extrabold uppercase tracking-[0.14em] text-ink-soft"
              >
                Invite code
              </label>
              <div className="mt-1.5 flex flex-col gap-2.5 sm:flex-row">
                <input
                  id="landing-code"
                  name="code"
                  className={cn(
                    "field min-w-0 flex-1 font-black uppercase tracking-[0.22em] placeholder:font-semibold placeholder:tracking-normal placeholder:text-ink-soft/50",
                    codeError && "border-coral",
                  )}
                  placeholder="K7-2Q"
                  value={code}
                  onChange={(event) => handleCodeChange(event.target.value)}
                  onKeyDown={(event) => {
                    if (event.key === "Enter") {
                      event.preventDefault();
                      void handleJoin();
                    }
                  }}
                  maxLength={5}
                  autoCapitalize="characters"
                  autoComplete="off"
                  autoCorrect="off"
                  spellCheck={false}
                  inputMode="text"
                  aria-invalid={codeError ? true : undefined}
                  aria-describedby={codeError ? "landing-code-error" : undefined}
                />
                <button
                  type="button"
                  className="btn btn-paper shrink-0 whitespace-nowrap px-5"
                  onClick={() => void handleJoin()}
                  disabled={busy !== null}
                >
                  {busy === "join" ? (
                    <LoaderCircle className="h-4 w-4 animate-spin" />
                  ) : (
                    <ArrowRight className="h-4 w-4" />
                  )}
                  {busy === "join" ? "Checking…" : "Join table"}
                </button>
              </div>
              {codeError && (
                <p
                  id="landing-code-error"
                  role="alert"
                  className="mt-2 text-sm font-bold text-coral-deep"
                >
                  {codeError}
                </p>
              )}
              <p className="mt-4 text-xs font-semibold leading-relaxed text-ink-faint">
                No signup. Your seat is remembered on this device. Invite links work for anyone on
                this network.
              </p>
            </form>
          </div>
        </main>

        <footer className="relative z-10 flex flex-wrap items-center justify-between gap-2 px-5 pb-5 text-[0.7rem] font-semibold text-parchment/45 sm:px-8 lg:px-12">
          <span>Unsettled Settlers — an unofficial, fan-made island adventure.</span>
          <span className="hidden items-center gap-1.5 sm:inline-flex">
            <span className="h-1.5 w-1.5 rounded-full bg-foam/70" />
            19 hexes · 9 harbors · endless grudges over ore
          </span>
        </footer>
      </div>

      <div className="grain-overlay" />
      <HowToPlayModal open={rulesOpen} onOpenChange={setRulesOpen} />
    </div>
  );
}
