import { Link, useNavigate } from "@tanstack/react-router";
import { BookOpen, Link2, LoaderCircle, LocateFixed, ScrollText, Users } from "lucide-react";
import { useCallback, useEffect, useMemo, useState } from "react";
import { toast } from "sonner";
import { Brand, BrandMark } from "@/components/Brand";
import { ConnectionBadge } from "@/components/ConnectionBadge";
import { ActionDock, PlayerRail, PromptBanner, ResourceHand } from "@/components/game/GameHud";
import {
  DiscardModal,
  GameOverModal,
  LogModal,
  MonopolyModal,
  StealModal,
  YearOfPlentyModal,
} from "@/components/game/GameModals";
import {
  BuildPanel,
  DevPanel,
  OffersPanel,
  TargetPicker,
  TradePanel,
} from "@/components/game/GamePanels";
import { HowToPlayModal } from "@/components/HowToPlayModal";
import { Modal } from "@/components/Modal";
import { copyText } from "@/lib/clipboard";
import { cn } from "@/lib/cn";
import {
  activeTargets,
  formatCode,
  inviteUrl,
  type PlacementMode,
  type TargetKind,
} from "@/lib/game";
import type {
  Command,
  DevCardView,
  OfferInput,
  Resource,
  ResourceCounts,
  View,
} from "@/protocol/game.gen";
import type { RoomView } from "@/protocol/room.gen";
import type { RoomSnapshot, RoomSocket } from "@/state/roomSocket";
import { BoardCanvas } from "@/three/LazyBoardCanvas";

interface GameViewProps {
  room: RoomView;
  socket: RoomSocket | null;
  snapshot: RoomSnapshot;
  recenterSignal: number;
  onRecenter: () => void;
}

/** Guards against a missing game payload, then mounts the hook-rich view. */
export function GameView(props: GameViewProps) {
  const game = props.room.game;
  if (!game) {
    return (
      <div className="bg-page grid min-h-dvh place-items-center">
        <div className="flex items-center gap-3 text-parchment/75">
          <LoaderCircle className="h-5 w-5 animate-spin text-gold" /> Setting up the board…
        </div>
      </div>
    );
  }
  return <GameViewInner {...props} game={game} />;
}

type PanelKind = "build" | "trade" | "dev" | null;

function GameViewInner({
  room,
  socket,
  snapshot,
  game,
  recenterSignal,
  onRecenter,
}: GameViewProps & { game: View }) {
  const navigate = useNavigate();
  const online = snapshot.connection === "connected";
  const board = game.board;

  const [mode, setMode] = useState<PlacementMode | null>(null);
  const [panel, setPanel] = useState<PanelKind>(null);
  const [listOpen, setListOpen] = useState(false);
  const [logOpen, setLogOpen] = useState(false);
  const [rulesOpen, setRulesOpen] = useState(false);
  const [playersOpen, setPlayersOpen] = useState(false);
  const [monopolyCard, setMonopolyCard] = useState<number | null>(null);
  const [pending, setPending] = useState<string | null>(null);

  const targets = useMemo(() => activeTargets(game, mode), [game, mode]);
  const me = game.players[game.yourIndex];
  const isHost = Boolean(snapshot.room?.players.find((p) => p.isYou)?.isHost);
  const showDock = game.isYourTurn && (game.phase === "roll" || game.phase === "action");
  const ownOffers = game.tradeOffers;

  // Any accepted move changes version: forget temporary placement/list state.
  useEffect(() => {
    setMode(null);
    setListOpen(false);
    setMonopolyCard(null);
    setPending(null);
  }, [game.version]);

  // Errors do not change the version; clear pending flags when a toast arrives.
  useEffect(() => {
    if (snapshot.toast) setPending(null);
  }, [snapshot.toast]);

  // Panels only belong to the local player's action phase. Collapse the
  // relevant slice into one string so the effect runs only on real turn/phase changes.
  const turnKey = `${game.phase}:${game.current}:${game.isYourTurn ? 1 : 0}`;
  useEffect(() => {
    setPanel(null);
    setMode(null);
    setListOpen(false);
  }, [turnKey]);

  const send = useCallback(
    (command: Command, pendingKey?: string) => {
      if (!socket) return false;
      const sent = socket.sendCommand(command);
      if (sent && pendingKey) setPending(pendingKey);
      return sent;
    },
    [socket],
  );

  const handleTarget = useCallback(
    (kind: TargetKind, id: number) => {
      if (!targets || !online) return;
      let command: Command | null = null;
      switch (targets.command) {
        case "place_settlement":
          if (kind === "vertex") command = { type: "place_settlement", vertex: id };
          break;
        case "place_road":
          if (kind === "edge") command = { type: "place_road", edge: id };
          break;
        case "build_road":
          if (kind === "edge") command = { type: "build_road", edge: id };
          break;
        case "build_settlement":
          if (kind === "vertex") command = { type: "build_settlement", vertex: id };
          break;
        case "build_city":
          if (kind === "vertex") command = { type: "build_city", vertex: id };
          break;
        case "move_robber":
          if (kind === "hex") command = { type: "move_robber", hex: id };
          break;
      }
      if (!command) return;
      socket?.sendCommand(command);
      setMode(null);
      setListOpen(false);
    },
    [online, socket, targets],
  );

  const handleTogglePanel = (next: Exclude<PanelKind, null>) => {
    setPanel((current) => (current === next ? null : next));
    setListOpen(false);
  };

  const handleChooseMode = (next: PlacementMode) => {
    setMode(next);
    setPanel(null);
  };

  const handlePlayDev = (card: DevCardView) => {
    if (card.kind === "monopoly") {
      setPanel(null);
      setMonopolyCard(card.id);
      return;
    }
    send({ type: "play_dev", devCardId: card.id }, `play-dev-${card.id}`);
    setPanel(null);
  };

  const handleBuyDev = () => {
    send({ type: "buy_dev" }, "buy_dev");
  };

  const handleBankTrade = (give: Resource, receive: Resource) =>
    send({ type: "bank_trade", give, receive });

  const handleCreateOffer = (offer: OfferInput) => send({ type: "create_offer", offer });

  const handleAcceptOffer = (offerId: number) => {
    send({ type: "accept_offer", offerId });
    setPanel(null);
  };

  const handleCancelOffer = (offerId: number) => {
    send({ type: "cancel_offer", offerId });
  };

  const handleDiscard = (picked: ResourceCounts) => {
    send({ type: "discard", resources: picked }, "discard");
  };

  const handleRematch = () => {
    if (!socket) return;
    if (socket.sendLobby({ type: "rematch" })) setPending("rematch");
  };

  const copyInvite = async () => {
    const ok = await copyText(inviteUrl(room.code));
    if (ok) {
      toast.success("Invite link copied — share it with a friend on this network.");
    } else {
      const fallback = await copyText(formatCode(room.code));
      if (fallback) toast.success("Invite code copied");
      else toast.error("Couldn't copy the invite link. Share the code by hand.");
    }
  };

  if (!board) {
    return (
      <div className="bg-page grid min-h-dvh place-items-center">
        <div className="flex items-center gap-3 text-parchment/75">
          <LoaderCircle className="h-5 w-5 animate-spin text-gold" /> Shuffling the island…
        </div>
      </div>
    );
  }

  const discardOpen = game.phase === "discard" && game.legal.oweDiscard > 0;
  const hand = me?.resources ?? { brick: 0, lumber: 0, wool: 0, grain: 0, ore: 0 };
  const stealTargets = game.legal.stealTargets;
  const gameOver = game.phase === "game_over";

  const iconButton =
    "grid h-9 w-9 place-items-center rounded-full border border-white/10 bg-sea-deep/50 text-parchment/80 backdrop-blur transition hover:border-white/25 hover:bg-white/12 hover:text-cream";

  const handBottom = showDock
    ? "bottom-[calc(env(safe-area-inset-bottom)+5.35rem)]"
    : "bottom-[calc(env(safe-area-inset-bottom)+0.9rem)]";
  const offersBottom = showDock
    ? "bottom-[calc(env(safe-area-inset-bottom)+11.9rem)]"
    : "bottom-[calc(env(safe-area-inset-bottom)+7.2rem)]";
  const pickerBottom = showDock
    ? "bottom-[calc(env(safe-area-inset-bottom)+11.9rem)]"
    : "bottom-[calc(env(safe-area-inset-bottom)+7.2rem)]";

  return (
    <div className="bg-page relative h-dvh w-full select-none overflow-hidden">
      {/* The 3D island */}
      <div className="absolute inset-0">
        <BoardCanvas
          board={board}
          view={game}
          events={snapshot.events}
          eventSeq={snapshot.eventSeq}
          targets={online ? targets : null}
          onTarget={handleTarget}
          resetSignal={recenterSignal}
        />
      </div>
      <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(ellipse_at_center,transparent_48%,rgba(5,20,23,0.55)_100%)]" />

      {/* ---------------------------------- Top HUD --------------------------------- */}
      <div className="pointer-events-none absolute inset-x-0 top-0 z-20 flex flex-col gap-2 p-3 lg:grid lg:grid-cols-[auto_minmax(0,1fr)_18.5rem] lg:items-start lg:gap-4 lg:p-4">
        <header className="pointer-events-auto flex items-center justify-between gap-2 lg:justify-start">
          <Link
            to="/"
            aria-label="Leave table and go home"
            className="hidden rounded-xl lg:inline-flex"
          >
            <Brand compact />
          </Link>
          <Link
            to="/"
            aria-label="Leave table and go home"
            className="grid h-10 w-10 place-items-center rounded-2xl border border-white/10 bg-sea-deep/50 backdrop-blur lg:hidden"
          >
            <BrandMark className="h-8 w-8" />
          </Link>

          <div className="flex items-center gap-1.5">
            <button
              type="button"
              onClick={() => void copyInvite()}
              className="inline-flex h-9 items-center gap-1.5 rounded-full border border-gold/30 bg-gold/12 px-3 text-xs font-extrabold tracking-[0.08em] text-gold backdrop-blur transition hover:bg-gold/20"
              title="Copy invite link"
              aria-label={`Copy invite link for table ${formatCode(room.code)}`}
              data-testid="game-invite-copy"
            >
              <Link2 className="h-3.5 w-3.5" />
              {formatCode(room.code)}
            </button>
            <ConnectionBadge status={snapshot.connection} compact />
            <button
              type="button"
              className={cn(iconButton, "lg:hidden")}
              onClick={() => setPlayersOpen(true)}
              aria-label="Players"
              title="Players"
            >
              <Users className="h-4 w-4" />
            </button>
            <button
              type="button"
              className={cn(iconButton, "hidden lg:grid")}
              onClick={onRecenter}
              aria-label="Recenter board"
              title="Recenter board"
            >
              <LocateFixed className="h-4 w-4" />
            </button>
            <button
              type="button"
              className={iconButton}
              onClick={() => setLogOpen(true)}
              aria-label="Action log"
              title="Action log"
            >
              <ScrollText className="h-4 w-4" />
            </button>
            <button
              type="button"
              className={iconButton}
              onClick={() => setRulesOpen(true)}
              aria-label="How to play"
              title="How to play"
            >
              <BookOpen className="h-4 w-4" />
            </button>
          </div>
        </header>

        <div className="mx-auto w-full max-w-[30rem] pointer-events-none lg:col-start-2 lg:row-start-1 lg:mx-0 lg:flex lg:justify-center">
          <PromptBanner
            view={game}
            targets={targets}
            listOpen={listOpen}
            hasMode={game.phase === "action" && mode !== null}
            online={online}
            onToggleList={() => setListOpen((v) => !v)}
            onCancelMode={() => {
              setMode(null);
              setListOpen(false);
            }}
          />
        </div>

        <PlayerRail
          view={game}
          className="pointer-events-auto hidden lg:col-start-3 lg:row-start-1 lg:flex"
        />
      </div>

      {/* Mobile recenter button, floating on the right edge above the hand */}
      <button
        type="button"
        className={cn(
          iconButton,
          "absolute right-3 z-20 grid lg:hidden",
          showDock
            ? "bottom-[calc(env(safe-area-inset-bottom)+11.9rem)]"
            : "bottom-[calc(env(safe-area-inset-bottom)+7.2rem)]",
        )}
        onClick={onRecenter}
        aria-label="Recenter board"
        title="Recenter board"
      >
        <LocateFixed className="h-4 w-4" />
      </button>

      {/* ------------------------------ Bottom: hand/dock --------------------------- */}
      <div
        className={cn(
          "pointer-events-none absolute inset-x-0 z-20 flex justify-center xl:hidden",
          handBottom,
        )}
      >
        <div className="pointer-events-auto">
          <ResourceHand view={game} variant="compact" />
        </div>
      </div>
      <div className="pointer-events-none absolute bottom-7 left-4 z-20 hidden xl:block">
        <div className="pointer-events-auto">
          <ResourceHand view={game} variant="desktop" />
        </div>
      </div>

      {showDock && (
        <div className="pointer-events-none absolute inset-x-0 bottom-[calc(env(safe-area-inset-bottom)+0.65rem)] z-30 flex justify-center px-3">
          <ActionDock
            view={game}
            online={online}
            panel={panel}
            onTogglePanel={handleTogglePanel}
            onRoll={() => send({ type: "roll" }, "roll")}
            onEndTurn={() => send({ type: "end_turn" }, "end_turn")}
          />
        </div>
      )}

      {/* --------------------------- Persistent open offers ------------------------ */}
      {ownOffers.length > 0 && panel === null && (
        <OffersPanel
          view={game}
          onAcceptOffer={handleAcceptOffer}
          onCancelOffer={handleCancelOffer}
          className={cn(
            "absolute left-3 right-3 z-20 mx-auto max-w-sm xl:inset-x-auto xl:bottom-4 xl:left-auto xl:right-4 xl:mx-0 xl:w-[18.5rem] xl:max-w-none",
            offersBottom,
          )}
        />
      )}

      {/* ------------------------------ Popover panels ----------------------------- */}
      {panel === "build" && (
        <div className="absolute inset-x-3 bottom-[calc(env(safe-area-inset-bottom)+4.55rem)] z-40 mx-auto w-auto max-w-[27rem] sm:inset-x-auto sm:left-1/2 sm:w-[27rem] sm:-translate-x-1/2 xl:bottom-[5.2rem]">
          <BuildPanel view={game} onChooseMode={handleChooseMode} onClose={() => setPanel(null)} />
        </div>
      )}
      {panel === "dev" && (
        <div className="absolute inset-x-3 bottom-[calc(env(safe-area-inset-bottom)+4.55rem)] z-40 mx-auto w-auto max-w-[28rem] sm:inset-x-auto sm:left-1/2 sm:w-[28rem] sm:-translate-x-1/2 xl:bottom-[5.2rem]">
          <DevPanel
            view={game}
            onPlay={handlePlayDev}
            onBuy={handleBuyDev}
            onClose={() => setPanel(null)}
          />
        </div>
      )}
      {panel === "trade" && (
        <div className="absolute inset-x-3 bottom-[calc(env(safe-area-inset-bottom)+4.55rem)] z-40 mx-auto w-auto max-w-[30rem] sm:inset-x-auto sm:left-1/2 sm:w-[30rem] sm:-translate-x-1/2 xl:bottom-[5.2rem]">
          <TradePanel
            view={game}
            onBankTrade={handleBankTrade}
            onCreateOffer={handleCreateOffer}
            onAcceptOffer={handleAcceptOffer}
            onCancelOffer={handleCancelOffer}
            onClose={() => setPanel(null)}
          />
        </div>
      )}
      {listOpen && targets && (
        <div
          className={cn(
            "absolute inset-x-3 z-40 flex justify-center xl:bottom-[5.4rem]",
            pickerBottom,
          )}
        >
          <TargetPicker
            board={board}
            targets={targets}
            onPick={handleTarget}
            onClose={() => setListOpen(false)}
          />
        </div>
      )}

      {/* --------------------------------- Modals ---------------------------------- */}
      <DiscardModal
        open={discardOpen}
        owed={game.legal.oweDiscard}
        hand={hand}
        pending={pending === "discard"}
        onConfirm={handleDiscard}
      />
      <StealModal
        open={game.phase === "steal" && game.isYourTurn && stealTargets.length > 0}
        targets={stealTargets.map((index) => game.players[index]).filter(Boolean)}
        indices={stealTargets}
        pending={pending === "steal"}
        onPick={(target) => send({ type: "steal", target }, "steal")}
      />
      <YearOfPlentyModal
        open={game.phase === "year_of_plenty" && game.isYourTurn}
        picksRemaining={game.picksRemaining}
        bank={game.bank}
        pending={pending === "choose_resource"}
        onPick={(resource) => send({ type: "choose_resource", resource }, "choose_resource")}
      />
      <MonopolyModal
        open={monopolyCard !== null}
        onOpenChange={(next) => {
          if (!next) setMonopolyCard(null);
        }}
        pending={pending === "play_dev"}
        onPick={(resource) => {
          if (monopolyCard === null) return;
          send({ type: "play_dev", devCardId: monopolyCard, resource }, "play_dev");
          setMonopolyCard(null);
        }}
      />
      <GameOverModal
        open={gameOver}
        view={game}
        isHost={isHost}
        pending={pending === "rematch"}
        onRematch={handleRematch}
        onLeave={() => void navigate({ to: "/" })}
      />

      <Modal
        open={playersOpen}
        onOpenChange={setPlayersOpen}
        title="Around the table"
        tone="dark"
        className="max-w-md"
      >
        <PlayerRail view={game} bare />
        <p className="mt-4 text-xs font-semibold leading-relaxed text-parchment/50">
          Public victory points are shown for rivals — hidden victory point cards stay secret until
          the game ends.
        </p>
      </Modal>
      <LogModal open={logOpen} onOpenChange={setLogOpen} log={game.log} />
      <HowToPlayModal open={rulesOpen} onOpenChange={setRulesOpen} />

      {/* Offline veil */}
      {!online && snapshot.connection !== "closed" && (
        <div className="pointer-events-none absolute inset-0 z-10 grid place-items-center">
          <div className="panel-soft mt-44 flex items-center gap-3 rounded-full px-5 py-3 text-sm font-extrabold text-cream shadow-panel">
            <LoaderCircle className="h-4 w-4 animate-spin text-gold" />
            Reconnecting to the table…
          </div>
        </div>
      )}
    </div>
  );
}
