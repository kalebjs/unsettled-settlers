import { createRootRoute, createRoute, createRouter, Link, Outlet } from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import { Brand } from "@/components/Brand";
import { GamePage } from "@/pages/GamePage";
import { JoinPage } from "@/pages/JoinPage";
import { LandingPage } from "@/pages/LandingPage";

function RootLayout() {
  return <Outlet />;
}

function NotFoundPage() {
  return (
    <div className="bg-page grid min-h-dvh place-items-center px-5">
      <div className="panel-paper w-full max-w-md rounded-[2rem] p-8 text-center">
        <div className="flex justify-center">
          <Brand />
        </div>
        <p className="eyebrow mt-6 text-gold-deep">Lost at sea</p>
        <h1 className="mt-1.5 text-3xl font-black tracking-[-0.03em] text-ink">
          This path isn't on the map.
        </h1>
        <p className="mt-2 text-sm font-medium leading-relaxed text-ink-soft">
          The page you were looking for drifted off. Let's get you back to dry land.
        </p>
        <Link to="/" className="btn btn-primary mt-6">
          <ArrowLeft className="h-4 w-4" /> Back home
        </Link>
      </div>
    </div>
  );
}

const rootRoute = createRootRoute({
  component: RootLayout,
  notFoundComponent: NotFoundPage,
});

const indexRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/",
  component: LandingPage,
});

const joinRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/join/$code",
  component: JoinPage,
});

const gameRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/game/$code",
  component: GamePage,
});

const routeTree = rootRoute.addChildren([indexRoute, joinRoute, gameRoute]);

export const router = createRouter({
  routeTree,
  defaultPreload: "intent",
  scrollRestoration: true,
});

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
