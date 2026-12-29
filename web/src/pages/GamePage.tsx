import { useQuery } from "@tanstack/react-query";
import { Link, useNavigate, useParams } from "@tanstack/react-router";
import { ArrowLeft, DoorOpen, LoaderCircle, LogIn, WifiOff } from "lucide-react";
import { useEffect, useRef } from "react";
import { toast } from "sonner";
import { Brand, BrandMark } from "@/components/Brand";
import { api } from "@/lib/api";
import { formatCode, normalizeCode } from "@/lib/game";
import { useRoomSocket } from "@/state/useRoom";
import { GameView } from "./GameView";
import { LobbyView } from "./LobbyView";

/**
 * Route component for /game/$code. Gates on the guest cookie, connects the
 * room socket, handles toasts/rematch navigation/removal, then renders the
 * lobby or the live 3D game.
 */
export function GamePage() {
  const params = useParams({ from: "/game/$code" });
  const navigate = useNavigate();
  const code = normalizeCode(params.code);
  const codeValid = code.length === 4;

  const sessionQuery = useQuery({ queryKey: ["session"], queryFn: api.getSession });
  const sampleQuery = useQuery({
    queryKey: ["sample-board"],
    queryFn: api.sampleBoard,
    staleTime: Infinity,
  });
  const session = sessionQuery.data ?? null;
  const canConnect = Boolean(session) && codeValid;

  const { socket, snapshot, resetSignal, recenter } = useRoomSocket(canConnect ? code : undefined);
  const lastNotice = useRef<number>(0);

  useEffect(() => {
    const notice = snapshot.toast;
    if (!notice || notice.id === lastNotice.current) return;
    lastNotice.current = notice.id;
    const id = `room-notice-${notice.id}`;
    if (notice.kind === "error") toast.error(notice.message, { id });
    else if (notice.kind === "success") toast.success(notice.message, { id });
    else toast(notice.message, { id });
  }, [snapshot.toast]);

  useEffect(() => {
    const next = snapshot.rematchCode;
    if (!next || next === code) return;
    toast.success("New table ready — your seat came along.");
    void navigate({ to: "/game/$code", params: { code: next } });
  }, [snapshot.rematchCode, code, navigate]);

  if (sessionQuery.isPending) {
    return <FullPageLoading label="Checking your seat…" />;
  }

  if (!codeValid) {
    return (
      <FullPageMessage
        icon={<DoorOpen className="h-6 w-6" />}
        eyebrow="Invite code"
        title="That table code doesn't look right."
        body="Table codes have four characters, like K7-2Q. Head home and enter the code again."
        actions={
          <Link to="/" className="btn btn-primary">
            <ArrowLeft className="h-4 w-4" /> Back home
          </Link>
        }
      />
    );
  }

  if (!session) {
    return (
      <FullPageMessage
        icon={<LogIn className="h-6 w-6" />}
        eyebrow={`Table ${formatCode(code)}`}
        title="Grab a seat first."
        body="We don't know your name yet on this device. Join the table with your name and you'll land straight in the lobby."
        actions={
          <>
            <Link to="/join/$code" params={{ code: formatCode(code) }} className="btn btn-primary">
              <LogIn className="h-4 w-4" /> Join table
            </Link>
            <Link to="/" className="btn btn-secondary">
              <ArrowLeft className="h-4 w-4" /> Back home
            </Link>
          </>
        }
      />
    );
  }

  if (snapshot.removed) {
    const removed = snapshot.removed;
    const notSeated = /seat|removed|not seated/i.test(removed);
    return (
      <FullPageMessage
        icon={<WifiOff className="h-6 w-6" />}
        eyebrow={`Table ${formatCode(code)}`}
        title={notSeated ? "You're not seated at this table." : "This table is out of reach."}
        body={
          notSeated
            ? removed
            : "The table may have expired or the invite code is no longer active. You can head home and open a fresh one."
        }
        actions={
          <>
            <Link to="/join/$code" params={{ code: formatCode(code) }} className="btn btn-primary">
              <LogIn className="h-4 w-4" /> Try joining
            </Link>
            <Link to="/" className="btn btn-secondary">
              <ArrowLeft className="h-4 w-4" /> Back home
            </Link>
          </>
        }
      />
    );
  }

  const room = snapshot.room;
  if (!room) {
    return <FullPageLoading label="Opening your table…" />;
  }

  if (room.status === "lobby") {
    return (
      <LobbyView
        room={room}
        socket={socket}
        connection={snapshot.connection}
        sampleBoard={sampleQuery.data}
      />
    );
  }

  return (
    <GameView
      room={room}
      socket={socket}
      snapshot={snapshot}
      recenterSignal={resetSignal}
      onRecenter={recenter}
    />
  );
}

function FullPageLoading({ label }: { label: string }) {
  return (
    <div className="bg-page relative grid min-h-dvh place-items-center overflow-hidden">
      <div className="pointer-events-none absolute -right-24 top-1/2 h-[34rem] w-[34rem] -translate-y-1/2 rounded-full bg-moss/20 blur-3xl" />
      <div className="relative flex flex-col items-center gap-5 text-center">
        <Brand />
        <span className="inline-flex items-center gap-2.5 rounded-full border border-white/10 bg-white/[0.06] px-4 py-2 text-sm font-bold text-parchment/75">
          <LoaderCircle className="h-4 w-4 animate-spin text-gold" />
          {label}
        </span>
      </div>
    </div>
  );
}

function FullPageMessage({
  icon,
  eyebrow,
  title,
  body,
  actions,
}: {
  icon: React.ReactNode;
  eyebrow: string;
  title: string;
  body: string;
  actions: React.ReactNode;
}) {
  return (
    <div className="bg-page relative flex min-h-dvh flex-col overflow-hidden">
      <header className="relative z-10 flex items-center justify-between px-5 py-5 sm:px-8">
        <Link
          to="/"
          aria-label="Unsettled Settlers home"
          className="inline-flex items-center gap-2.5"
        >
          <BrandMark className="h-9 w-9" />
          <span className="text-[1.05rem] font-extrabold tracking-[-0.03em] text-cream">
            Unsettled Settlers
          </span>
        </Link>
      </header>
      <main className="relative z-10 flex flex-1 items-center justify-center px-5 pb-16">
        <div className="panel-paper w-full max-w-lg rounded-[2rem] p-7 sm:p-9">
          <span className="grid h-12 w-12 place-items-center rounded-2xl bg-coral/15 text-coral-deep">
            {icon}
          </span>
          <p className="eyebrow mt-4 text-gold-deep">{eyebrow}</p>
          <h1 className="mt-1.5 text-balance text-[2rem] font-black leading-[1.03] tracking-[-0.035em] text-ink sm:text-[2.35rem]">
            {title}
          </h1>
          <p className="mt-3 text-sm font-medium leading-relaxed text-ink-soft">{body}</p>
          <div className="mt-6 flex flex-wrap gap-2.5">{actions}</div>
        </div>
      </main>
    </div>
  );
}
