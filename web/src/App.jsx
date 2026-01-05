import React, { useState, useEffect, useRef } from 'react';

// Icons
import { User, Cpu, WifiOff, Loader2 } from 'lucide-react';
import confetti from 'canvas-confetti';

const ROWS = 6;
const COLS = 7;

function App() {
    const [socket, setSocket] = useState(null);
    const [status, setStatus] = useState('connecting'); // connecting, queued, playing, finished, disconnected
    const [gameState, setGameState] = useState(null);
    const [playerId, setPlayerId] = useState(null);
    const [error, setError] = useState(null);

    // Initialize Connection
    useEffect(() => {
        // Generate random ID for this session if not stored
        let storedId = sessionStorage.getItem('userId');
        if (!storedId) {
            storedId = 'user-' + Math.random().toString(36).substr(2, 9);
            sessionStorage.setItem('userId', storedId);
        }
        setPlayerId(storedId);

        // Connect
        const ws = new WebSocket(`ws://localhost:8080/ws?userId=${storedId}`);

        ws.onopen = () => {
            console.log('Connected');
            setStatus('queued'); // Initially queued until game start msg
        };

        ws.onmessage = (event) => {
            const msg = JSON.parse(event.data);
            handleMessage(msg);
        };

        ws.onclose = () => {
            console.log('Disconnected');
            setStatus('disconnected');
        };

        ws.onerror = (err) => {
            console.error(err);
            setError('Connection Error');
        };

        setSocket(ws);

        return () => {
            ws.close();
        };
    }, []);

    const handleMessage = (msg) => {
        switch (msg.type) {
            case 'game_start':
                setStatus('playing');
                break;
            case 'state_update':
                setGameState(msg.payload);
                if (msg.payload.status === 2 || msg.payload.status === 3) {
                    setStatus('finished');
                    if (msg.payload.winner === msg.payload.youAre) {
                        confetti();
                    }
                }
                break;
            case 'game_end':
                // msg.payload reason
                break;
            default:
                break;
        }
    };

    const sendMove = (col) => {
        if (socket && status === 'playing') {
            socket.send(JSON.stringify({ col }));
        }
    };

    // Render Helpers
    const renderCell = (r, c) => {
        let val = 0;
        if (gameState && gameState.board) {
            val = gameState.board[r][c];
        }

        let color = 'bg-gray-700';
        if (val === 1) color = 'bg-red-500';
        if (val === 2) color = 'bg-yellow-500';

        return (
            <div
                key={`${r}-${c}`}
                className={`w-12 h-12 rounded-full ${color} transition-all duration-300 shadow-inner`}
            />
        );
    };

    const renderBoard = () => {
        if (!gameState) return null;

        const grid = [];
        for (let r = 0; r < ROWS; r++) {
            for (let c = 0; c < COLS; c++) {
                grid.push(renderCell(r, c));
            }
        }

        return (
            <div className="grid grid-cols-7 gap-2 bg-blue-600 p-4 rounded-lg shadow-2xl border-4 border-blue-800 relative">
                {/* Click handlers overlay */}
                <div className="absolute inset-0 grid grid-cols-7 z-10">
                    {Array.from({ length: COLS }).map((_, c) => (
                        <div
                            key={c}
                            onClick={() => sendMove(c)}
                            className="cursor-pointer hover:bg-white/10 transition-colors h-full"
                        />
                    ))}
                </div>
                {grid}
            </div>
        );
    };

    return (
        <div className="min-h-screen bg-gray-900 flex flex-col items-center justify-center p-4">
            <h1 className="text-4xl font-bold mb-8 text-transparent bg-clip-text bg-gradient-to-r from-blue-400 to-purple-600">
                4-in-a-Row
            </h1>

            {status === 'connecting' && (
                <div className="flex items-center gap-2 text-xl animate-pulse">
                    <Loader2 className="animate-spin" /> Connecting...
                </div>
            )}

            {status === 'queued' && (
                <div className="flex flex-col items-center gap-4 text-center">
                    <div className="bg-gray-800 p-6 rounded-xl animate-pulse border border-gray-700">
                        <h2 className="text-2xl font-semibold mb-2">Finding Opponent...</h2>
                        <p className="text-gray-400">Please wait while we match you.</p>
                        <p className="text-xs text-gray-500 mt-4">If no one joins in 10s, you'll play against a Bot.</p>
                    </div>
                </div>
            )}

            {status === 'disconnected' && (
                <div className="flex flex-col items-center gap-4 text-red-500">
                    <WifiOff size={48} />
                    <h2 className="text-2xl">Disconnected</h2>
                    <p>Trying to reconnect...</p>
                </div>
            )}

            {(status === 'playing' || status === 'finished') && gameState && (
                <div className="flex flex-col items-center gap-6">
                    {/* HUD */}
                    <div className="flex items-center justify-between w-full max-w-md px-4">
                        <div className={`p-3 rounded-lg flex items-center gap-2 ${gameState.youAre === 1 ? 'bg-red-500/20 text-red-400 border border-red-500/50' : 'bg-gray-800 text-gray-400'}`}>
                            <User /> You (P1)
                        </div>
                        <div className="text-2xl font-bold font-mono">
                            {status === 'finished' ? 'GAME OVER' : (
                                gameState.turn === gameState.youAre ? "YOUR TURN" : "OPPONENT'S TURN"
                            )}
                        </div>
                        <div className={`p-3 rounded-lg flex items-center gap-2 ${gameState.youAre === 2 ? 'bg-yellow-500/20 text-yellow-400 border border-yellow-500/50' : 'bg-gray-800 text-gray-400'}`}>
                            {/* Check if opponent is bot? Backend doesn't explicitly send "opponent type". */}
                            <User /> Opponent (P2)
                        </div>
                    </div>

                    {/* Board */}
                    {renderBoard()}

                    {/* Game Over Message */}
                    {status === 'finished' && (
                        <div className="mt-4 p-4 bg-gray-800 rounded-xl border border-gray-700 text-center animate-bounce">
                            {gameState.winner === gameState.youAre ? (
                                <span className="text-green-400 text-2xl font-bold">YOU WON! 🎉</span>
                            ) : gameState.winner === 0 ? (
                                <span className="text-gray-400 text-2xl">DRAW</span>
                            ) : (
                                <span className="text-red-400 text-2xl font-bold">YOU LOST 💀</span>
                            )}
                        </div>
                    )}
                </div>
            )}
        </div>
    );
}

export default App;
