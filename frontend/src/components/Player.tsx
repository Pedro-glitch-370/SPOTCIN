import { useAudio } from "../hooks/useAudio";
import type { Song } from "../types/song";
import { api, getToken } from "../services/api";
import { useCallback, useEffect, useRef, useState } from "react";
import Cin from "../assets/Cin.png";
import { fmt } from "../utils/format";
import { NextIcon, NoteIcon, PauseIcon, PlayIcon, PrevIcon } from "./Icons";

interface Props {
  song: Song | null;
  onClose: () => void;
  autoPlay?: boolean;
  // ausentes quando não há faixa anterior/próxima
  onPrev?: (wasPlaying: boolean) => void;
  onNext?: (wasPlaying: boolean) => void;
}

const AUTOSAVE_MS = 15_000;
// perto do fim, a próxima abertura começa do zero
const END_MARGIN_SEG = 5;

// motivo do erro, descoberto consultando o servidor
type Failure =
  | "offline"
  | "server_down"
  | "unavailable"
  | "server"
  | "decode"
  | "network"
  | "play";

const FAILURE_TEXT: Record<Failure, { title: string; desc: string }> = {
  offline: {
    title: "Sem conexão com a internet",
    desc: "Verifique sua rede. A reprodução tenta de novo sozinha quando a conexão voltar.",
  },
  server_down: {
    title: "Servidor fora do ar",
    desc: "Não foi possível conectar ao SPOTCIN. Tente novamente em instantes.",
  },
  unavailable: {
    title: "Faixa indisponível",
    desc: "Esta faixa não está disponível no momento.",
  },
  server: {
    title: "Erro no servidor",
    desc: "O servidor não conseguiu entregar esta faixa.",
  },
  decode: {
    title: "Não foi possível tocar esta faixa",
    desc: "O arquivo de áudio está corrompido ou num formato não suportado.",
  },
  network: {
    title: "Conexão interrompida",
    desc: "A transmissão parou de receber dados. Tente novamente para continuar de onde parou.",
  },
  play: {
    title: "Reprodução bloqueada",
    desc: "O navegador não deixou iniciar o áudio. Tente novamente.",
  },
};

const AUTO_RETRY_ON_ONLINE: Failure[] = ["offline", "server_down", "network"];
const AUTO_RETRY_POLL_MS = 5_000;

export function Player({ song, onClose, autoPlay = false, onPrev, onNext }: Props) {
  const [resumeMsg, setResumeMsg] = useState<string | null>(null);

  const src = song ? api.streamUrl(song.id) : null;
  const { currentTime, duration, buffered, playing, loading, error, play, pause, seek, retry } =
    useAudio(src);

  // para retomar tocando depois de um erro
  const wantsPlayRef = useRef(autoPlay);
  const userPlay = useCallback(() => {
    wantsPlayRef.current = true;
    play();
  }, [play]);
  const userPause = useCallback(() => {
    wantsPlayRef.current = false;
    pause();
  }, [pause]);

  // para salvar no desmontar
  const timeRef = useRef(0);
  const durationRef = useRef(0);
  useEffect(() => {
    timeRef.current = currentTime;
    durationRef.current = duration;
  }, [currentTime, duration]);

  // só salva depois de retomar, senão abrir e fechar rápido gravaria 0
  const resumedRef = useRef(false);
  const [savedPos, setSavedPos] = useState<number | null>(null);

  const songId = song?.id;

  // quando o <audio> falha, pergunta ao servidor o motivo
  const [failure, setFailure] = useState<Failure | null>(null);
  const [checking, setChecking] = useState(false);
  useEffect(() => {
    if (!error || !songId) {
      setFailure(null);
      return;
    }
    if (error === "play") {
      setFailure("play");
      return;
    }
    if (!navigator.onLine) {
      setFailure("offline");
      return;
    }
    let cancelled = false;
    setChecking(true);
    api
      .probeStream(songId)
      .then((status) => {
        if (cancelled) return;
        if (status === "network") setFailure("server_down");
        else if (status === 404) setFailure("unavailable");
        else if (status >= 500) setFailure("server");
        else if (error === "decode" || error === "src") setFailure("decode");
        else setFailure("network");
      })
      .finally(() => {
        if (!cancelled) setChecking(false);
      });
    return () => {
      cancelled = true;
    };
  }, [error, songId]);

  const handleRetry = useCallback(() => {
    retry({ at: timeRef.current, play: wantsPlayRef.current });
  }, [retry]);

  // tenta de novo sozinho quando a internet ou o servidor voltarem
  useEffect(() => {
    if (!failure || !songId || !AUTO_RETRY_ON_ONLINE.includes(failure)) return;
    window.addEventListener("online", handleRetry);
    const id = setInterval(() => {
      if (!navigator.onLine) return;
      api.probeStream(songId).then((status) => {
        if (status === 200 || status === 206) handleRetry();
      });
    }, AUTO_RETRY_POLL_MS);
    return () => {
      window.removeEventListener("online", handleRetry);
      clearInterval(id);
    };
  }, [failure, songId, handleRetry]);

  const save = useCallback(
    (keepalive = false) => {
      if (!songId || !resumedRef.current || !getToken()) return;
      const d = durationRef.current;
      let pos = timeRef.current;
      if (d > 0 && pos >= d - END_MARGIN_SEG) pos = 0; // terminou: recomeça do início
      api.putPlayback(songId, pos, keepalive).catch(() => {});
    },
    [songId],
  );

  useEffect(() => {
    if (!songId) return;
    let cancelled = false;
    api
      .getPlayback(songId)
      .then((p) => {
        if (!cancelled) setSavedPos(p && p.posicao_seg > 0 ? p.posicao_seg : 0);
      })
      .catch(() => {
        if (!cancelled) setSavedPos(0);
      });
    return () => {
      cancelled = true;
    };
  }, [songId]);

  // retoma quando a duração e a posição salva já forem conhecidas
  useEffect(() => {
    if (resumedRef.current || duration <= 0 || savedPos === null) return;
    const pos = savedPos;
    resumedRef.current = true;
    const resume = pos > 0 && pos < duration - END_MARGIN_SEG;
    if (resume) seek(pos);
    if (autoPlay) userPlay();
    if (resume) {
      setResumeMsg(`Continuando de ${fmt(pos)}.`);
      const t = setTimeout(() => setResumeMsg(null), 3000);
      return () => clearTimeout(t);
    }
  }, [duration, savedPos, seek, userPlay, autoPlay]);

  // salva ao pausar e periodicamente enquanto toca
  const wasPlayingRef = useRef(false);
  useEffect(() => {
    if (wasPlayingRef.current && !playing) save();
    wasPlayingRef.current = playing;
    if (!playing) return;
    const id = setInterval(() => save(), AUTOSAVE_MS);
    return () => clearInterval(id);
  }, [playing, save]);

  // salva ao fechar o player, trocar de faixa ou fechar a aba
  useEffect(() => {
    const onPageHide = () => save(true);
    window.addEventListener("pagehide", onPageHide);
    return () => {
      window.removeEventListener("pagehide", onPageHide);
      save(true);
    };
  }, [save]);

  if (!song) {
    return (
      <div className="player-empty">
        <div className="player-empty-icon" aria-hidden="true">
          <NoteIcon size={28} />
        </div>
        <strong>Nada tocando agora</strong>
        <span>Escolha uma faixa no catálogo para começar a ouvir.</span>
      </div>
    );
  }

  const bufferPct = duration > 0 ? (buffered / duration) * 100 : 0;

  return (
    <div className="player-conteiner">
      <div className="player">
        <button className="close-btn" onClick={onClose} aria-label="Fechar player">
          ✕
        </button>
        <div className="player-header">
          <img className="player-cover" src={api.coverUrl(song)} alt="" />
          <div>
            <h2>{song.title}</h2>
            <div className="muted">
              {song.mime_type}
            </div>
          </div>
        </div>

        {error && (
          <div className="player-error" role="alert">
            <div className="player-error-icon" aria-hidden="true">!</div>
            <div className="player-error-body">
              {checking || !failure ? (
                <strong>Verificando o problema…</strong>
              ) : (
                <>
                  <strong>{FAILURE_TEXT[failure].title}</strong>
                  <span>{FAILURE_TEXT[failure].desc}</span>
                  <div className="player-error-actions">
                    {failure !== "decode" && (
                      <button onClick={handleRetry}>Tentar novamente</button>
                    )}
                    {(failure === "unavailable" || failure === "decode") && onNext && (
                      <button className="secondary" onClick={() => onNext(wantsPlayRef.current)}>
                        Próxima faixa
                      </button>
                    )}
                  </div>
                </>
              )}
            </div>
          </div>
        )}

        {loading && !error && (
          <div className="player-loading" role="status" aria-live="polite">
            <img src={Cin} alt="" className="player-loading-logo" />
            <span>Carregando…</span>
          </div>
        )}

        <div className="bar-row">
          <span className="bar-label">Reprodução</span>
          <div className="bar-track">
            <input
              type="range"
              min={0}
              max={duration || 0}
              step={0.1}
              value={currentTime}
              onChange={(e) => seek(Number(e.target.value))}
              className="progress"
            />
            </div>
        </div>

        <div className="time-row">
          <span>{fmt(currentTime)}</span>
          <span>{fmt(duration)}</span>
        </div>

        <div className="bar-row">
          <span className="bar-label">Buffer</span>
          <div className="bar-track">
            <div className="buffer-bar" style={{ width: `${bufferPct}%` }} />
          </div>
        </div>
        <div className="time-row">
          <span>{fmt(buffered)}</span>
          <span>{fmt(duration)}</span>
        </div>

        <div className="controls controls-main">
          <button
            className="skip-btn"
            onClick={() => onPrev?.(playing)}
            disabled={!onPrev}
            aria-label="Faixa anterior"
            title="Faixa anterior"
          >
            <PrevIcon />
          </button>
          <button
            className="play-btn"
            onClick={playing ? userPause : userPlay}
            aria-label={playing ? "Pausar" : "Reproduzir"}
            title={playing ? "Pausar" : "Reproduzir"}
          >
            {playing ? <PauseIcon size={26} /> : <PlayIcon size={26} />}
          </button>
          <button
            className="skip-btn"
            onClick={() => onNext?.(playing)}
            disabled={!onNext}
            aria-label="Próxima faixa"
            title="Próxima faixa"
          >
            <NextIcon />
          </button>
        </div>
      </div>
      {resumeMsg && <div className="health">{resumeMsg}</div>}
    </div>
  );
}
