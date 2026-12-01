import { useEffect, useState } from "react";
import { api } from "../services/api";
import type { HealthReady } from "../types/song";

export function HealthIndicator() {
  const [health, setHealth] = useState<HealthReady | null>(null);
  const [offline, setOffline] = useState(false);

  useEffect(() => {
    let cancelled = false;

    const check = async () => {
      try {
        const h = await api.healthReady();
        if (!cancelled) {
          setHealth(h);
          setOffline(false);
        }
      } catch {
        if (!cancelled) {
          setHealth(null);
          setOffline(true);
        }
      }
    };

    check();
    const t = setInterval(check, 10000);
    return () => {
      cancelled = true;
      clearInterval(t);
    };
  }, []);

  // tudo certo (ou ainda verificando): não mostra nada
  if (!offline && (!health || health.status === "ok")) return null;

  return (
    <div className="health bad" role="status">
      <div className="health-main">
        <span className="dot" />
        <span className="health-text">
          {offline ? "Servidor fora do ar" : "Alguns serviços estão instáveis"}
        </span>
      </div>
      {health?.checks && (
        <ul className="checks">
          {Object.entries(health.checks).map(([k, v]) => (
            <li key={k}>
              {k}: {v}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}