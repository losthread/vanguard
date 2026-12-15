import ChessBoard from "../components/board";

export default function Home() {
  return (
    <main className="flex min-h-screen flex-col items-center gap-8 bg-[#171717] px-4 py-10">
      <header className="w-full max-w-5xl">
        <h1 className="text-3xl font-bold text-white">Vanguard</h1>
        <p className="mt-2 text-sm text-zinc-400">Chess engine</p>
      </header>

      <ChessBoard />
    </main>
  );
}