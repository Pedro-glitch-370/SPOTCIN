import { useCallback, useEffect, useRef, useState } from "react";

// erro bruto do <audio>; o Player descobre o motivo consultando o servidor
export type AudioErrorKind = "network" | "src" | "decode" | "stalled" | "play";

export interface AudioState {
  currentTime: number;
  duration: number;
  buffered: number; // a partir de currentTime
  playing: boolean;
  loading: boolean;
  error: AudioErrorKind | null;
}

// sem dados por mais que isso, considera a conexão perdida
const STALL_TIMEOUT_MS = 20_000;

const INITIAL: AudioState = {
  currentTime: 0,
  duration: 0,
  buffered: 0,
  playing: false,
  loading: false,
  error: null,
};

export function useAudio(src: string | null) {
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const [state, setState] = useState<AudioState>(INITIAL);
  // o próprio hook pausou por travamento: se os dados voltarem, retoma tocando
  const pausedByStallRef = useRef(false);

  // cria o <audio> uma vez só
  useEffect(() => {
    const el = new Audio(); // cria o elemento fora do DOM
    el.preload = "auto"; // avisa ao navegador que o arquivo todo deve ser baixado assim que tiver a URL
    audioRef.current = el; // audio é guardado em audioRef, um objeto mutável com valor que persiste entre renderizações

    const onTime = () => {
      // fim do trecho baixado que contém o ponto atual (após um seek pode não haver)
      let buffered = el.currentTime;
      for (let i = 0; i < el.buffered.length; i++) {
        if (el.buffered.start(i) <= el.currentTime && el.currentTime <= el.buffered.end(i)) {
          buffered = el.buffered.end(i);
          break;
        }
      }
      setState((s) => ({
        ...s,
        currentTime: el.currentTime,
        duration: el.duration || 0,
        buffered,
      }));
    };
    const onPlay = () => setState((s) => ({ ...s, playing: true }));
    const onPause = () => setState((s) => ({ ...s, playing: false }));
    // buffer vazio (waiting) ou buscando outra posição (seeking): mostra carregando
    const onWaiting = () => setState((s) => ({ ...s, loading: true }));
    // voltou a ter dados; se tinha sido dado como travado, some o erro
    const onReady = () => {
      if (pausedByStallRef.current) {
        pausedByStallRef.current = false;
        el.play().catch(() => {});
      }
      setState((s) => ({ ...s, loading: false, error: s.error === "stalled" ? null : s.error }));
    };
    const onError = () => {
      // sem src (troca de faixa) o navegador também dispara error: ignora
      if (!el.getAttribute("src")) return;
      const code = el.error?.code;
      const kind: AudioErrorKind = code === 2 ? "network" : code === 3 ? "decode" : "src";
      setState((s) => ({ ...s, error: kind, loading: false, playing: false }));
    };

    // estados que o <audio> do navegador emite quando algo acontece com ele
    // aí o hook manda pra interface refletir o que tá acontecendo na hora
    el.addEventListener("timeupdate", onTime);
    el.addEventListener("progress", onTime);
    el.addEventListener("play", onPlay);
    el.addEventListener("pause", onPause);
    el.addEventListener("waiting", onWaiting);
    el.addEventListener("seeking", onWaiting);
    el.addEventListener("canplay", onReady);
    el.addEventListener("playing", onReady);
    el.addEventListener("seeked", onReady);
    el.addEventListener("error", onError);

    return () => {
      el.pause();
      el.removeEventListener("timeupdate", onTime);
      el.removeEventListener("progress", onTime);
      el.removeEventListener("play", onPlay);
      el.removeEventListener("pause", onPause);
      el.removeEventListener("waiting", onWaiting);
      el.removeEventListener("seeking", onWaiting);
      el.removeEventListener("canplay", onReady);
      el.removeEventListener("playing", onReady);
      el.removeEventListener("seeked", onReady);
      el.removeEventListener("error", onError);
      el.src = "";
    };
  }, []);

  // troca de faixa (sempre começa do zero, quem pula é o Player via seek)
  useEffect(() => {
    const el = audioRef.current;
    if (!el) return;

    pausedByStallRef.current = false;
    el.pause(); // para parar o áudio anterior, caso o usuário não dê pausa
    el.removeAttribute("src"); // descarregar o áudio antigo
    el.load();
    setState(INITIAL); // reseta o estado

    if (!src) {
      return;
    }
    el.src = src;
    el.load();
    setState((s) => ({ ...s, error: null, loading: true }));
  }, [src]);

  // carregando por tempo demais: trata como conexão perdida
  useEffect(() => {
    if (!state.loading || state.error) return;
    const t = setTimeout(() => {
      // pausa para o botão voltar a "Reproduzir"
      const el = audioRef.current;
      if (el && !el.paused) {
        pausedByStallRef.current = true;
        el.pause();
      }
      setState((s) => (s.loading ? { ...s, error: "stalled", loading: false } : s));
    }, STALL_TIMEOUT_MS);
    return () => clearTimeout(t);
  }, [state.loading, state.error]);

  const play = useCallback(() => {
    const el = audioRef.current;
    if (!el || !el.getAttribute("src")) return;
    el.play().catch((e: unknown) => {
      // AbortError: o play foi interrompido por pause/troca de faixa, não é erro
      if (e instanceof DOMException && e.name === "AbortError") return;
      // se o próprio <audio> já registrou o erro (ex.: 404), mantém o dele
      setState((s) => (s.error ? s : { ...s, error: "play" }));
    });
  }, []);

  const pause = useCallback(() => audioRef.current?.pause(), []);

  const seek = useCallback((seconds: number) => {
    const el = audioRef.current;
    if (!el) return;
    if (seconds < 0) seconds = 0;
    if (Number.isFinite(el.duration) && seconds > el.duration) seconds = el.duration - 0.1;
    el.currentTime = seconds;
  }, []);

  const retry = useCallback(
    (resume: { at: number; play: boolean }) => {
      const el = audioRef.current;
      if (!el || !src) return;
      pausedByStallRef.current = false;
      el.src = src;
      el.load();
      setState((s) => ({ ...s, error: null, loading: true }));
      const onMeta = () => {
        if (resume.at > 0) el.currentTime = resume.at;
        if (resume.play) play();
      };
      el.addEventListener("loadedmetadata", onMeta, { once: true });
    },
    [src, play],
  );

  return { ...state, play, pause, seek, retry };
}
