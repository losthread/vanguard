/**
 * @author: Parth Naik
 * chessboard component
 */

"use client";

import { useState, type ComponentProps } from "react";
import dynamic from "next/dynamic";
import { Chess, type Color } from "chess.js";

// react-chessboard is not SSR-safe so skip server render.
const Chessboard = dynamic(() => import("react-chessboard").then((m) => m.Chessboard), {
  ssr: false,
});

const buttonClass =
  "rounded-md bg-zinc-200 px-4 py-2 text-sm text-zinc-900 hover:bg-zinc-300 disabled:opacity-40 dark:bg-zinc-700 dark:text-white dark:hover:bg-zinc-600";

export default function ChessBoard() {
  const [game] = useState(() => new Chess());

  const [fen, setFen] = useState(game.fen());
  const [history, setHistory] = useState<string[]>([]);
  const [playerColor, setPlayerColor] = useState<Color>("w");
  const [isThinking, setIsThinking] = useState(false);
  const [error, setError] = useState("");

  const isPlayerTurn = !isThinking && game.turn() === playerColor && !game.isGameOver();

  const canUndo = !isThinking && history.length > (playerColor === "b" ? 1 : 0);

  function sync() {
    setFen(game.fen());
    setHistory(game.history());
  }

  async function requestEngineMove() {
    setIsThinking(true);
    setError("");

    try {
      const response = await fetch(`${process.env.NEXT_PUBLIC_API_URL}/api/move`, {
        method: "POST",
        headers: {"Content-Type": "application/json"},
        body: JSON.stringify({fen: game.fen(), depth: 4}),
      });

      if (!response.ok) 
        throw new Error(await response.text());

      const data: {bestmove: string} = await response.json();

      if (data.bestmove) {
        game.move({
          from: data.bestmove.slice(0, 2),
          to: data.bestmove.slice(2, 4),
          promotion: data.bestmove[4] || "q",
        });
      }

      sync();
    } 
    catch (err) {
      setError(err instanceof Error ? err.message : "Engine request failed");
    } 
    finally {
      setIsThinking(false);
    }
  }

  function handlePieceDrop({sourceSquare,targetSquare,}: {sourceSquare: string; targetSquare: string | null;}) {
    if (!isPlayerTurn || !targetSquare) 
      return false;

    try {
      game.move({ from: sourceSquare, to: targetSquare, promotion: "q" });
    } 
    catch {
      return false;
    }

    sync();
    if (!game.isGameOver()) void requestEngineMove();
      return true;
  }

function newGame(color: Color) {
    if (isThinking)
      return;

    game.reset();
    setPlayerColor(color);
    setError("");
    sync();

    // White moves first, so the engine opens when the player is black
    if (color === "b") 
      void requestEngineMove();
  }

  function undo() {
    if (!canUndo) 
      return;

    // remove the engine's reply, then the player's move
    game.undo();
    if (game.turn() !== playerColor) 
      game.undo();

    setError("");
    sync();
  }

  function getStatus() {
    if (game.isCheckmate()) {
      return `Checkmate - ${game.turn() === "w" ? "Black" : "White"} wins`;
    }
    if (game.isStalemate()) 
      return "Draw - stalemate";
    if (game.isDraw()) 
      return "Draw";
    if (isThinking) 
      return "Vanguard is thinking...";

    const side = game.turn() === "w" ? "White" : "Black";
    return `${side} to move${game.isCheck() ? " - Check" : ""}`;
  }

  const options = {
    position: fen,
    boardOrientation: playerColor === "w" ? "white" : "black",
    allowDragging: isPlayerTurn,
    onPieceDrop: handlePieceDrop,
    boardStyle: {borderRadius: "8px", overflow: "hidden" as const},
    darkSquareStyle: {backgroundColor: "#b58863"},
    lightSquareStyle: {backgroundColor: "#f0d9b5"},
    showNotation: true,
  } satisfies ComponentProps<typeof Chessboard>["options"];

  return (
    <div className="grid w-full max-w-5xl grid-cols-1 items-stretch gap-6 md:grid-cols-[3fr_2fr]">
      <div className="aspect-square w-full max-w-150 min-w-0">
        <Chessboard options={options} />
      </div>

      <div className="relative min-h-105 min-w-0 md:min-h-0">
        <div className="flex h-105 min-h-0 min-w-0 flex-col gap-4 overflow-hidden rounded-lg border border-zinc-200 bg-zinc-100 p-5 md:absolute md:inset-0 md:h-auto dark:border-zinc-800 dark:bg-zinc-900">
          <div className="shrink-0">
            <h2 className="text-lg font-semibold text-zinc-900 dark:text-white">Vanguard</h2>
            <p className="mt-1 text-sm text-zinc-500 dark:text-zinc-400">{getStatus()}</p>
          </div>

          {error && <p className="shrink-0 text-sm text-red-500 dark:text-red-400">{error}</p>}

          <div className="flex shrink-0 flex-wrap gap-2">
            <button onClick={undo} disabled={!canUndo} className={buttonClass}>
              Undo
            </button>
            <button
              onClick={() => newGame(playerColor)}
              disabled={isThinking}
              className={buttonClass}
            >
              New game
            </button>
            <button
              onClick={() => newGame(playerColor === "w" ? "b" : "w")}
              disabled={isThinking}
              className={buttonClass}
            >
              Play as {playerColor === "w" ? "Black" : "White"}
            </button>
          </div>

          <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-md bg-white p-3 dark:bg-zinc-950">
            <h3 className="mb-3 shrink-0 text-sm font-medium text-zinc-500 dark:text-zinc-400">
              Move history
            </h3>

            <div className="min-h-0 flex-1 overflow-y-auto overflow-x-hidden">
              <div className="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
                {Array.from(
                  { length: Math.ceil(history.length / 2) },
                  (_, i) => (
                    <div key={i} className="contents">
                      <span className="text-zinc-400 dark:text-zinc-500">
                        {i + 1}. {history[i * 2]}
                      </span>
                      <span className="text-zinc-700 dark:text-zinc-300">
                        {history[i * 2 + 1] || ""}
                      </span>
                    </div>
                  )
                )}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}