import ChessBoard from "../components/board";
import ThemeToggle from "../components/theme-toggle";

export default function Home() {
  return (
    <main className="flex min-h-screen flex-col items-center gap-8 bg-white px-4 py-10 dark:bg-[#171717]">
      <header className="flex w-full max-w-5xl items-start justify-between gap-4">
        <div>
          <h1 className="text-3xl font-bold text-zinc-900 dark:text-white">Vanguard</h1>
          <p className="mt-2 text-sm text-zinc-500 dark:text-zinc-400">Chess engine</p>
        </div>

        <ThemeToggle />
      </header>

      <ChessBoard />
    </main>
  );
}
