import { useCallback, useEffect, useState } from "react";
import { onboardingApi, onboardingErrorText, toAppError } from "./api";
import { OnboardingWizard } from "./OnboardingWizard";

type State = "loading" | "required" | "skip";

export function OnboardingGate() {
  const [state, setState] = useState<State>("loading");
  const [error, setError] = useState("");

  const check = useCallback(async () => {
    try {
      const st = await onboardingApi.status();
      setState(st.required ? "required" : "skip");
      setError("");
    } catch (e) {
      setError(onboardingErrorText(toAppError(e)));
      setState("skip");
    }
  }, []);

  useEffect(() => { check(); }, [check]);

  useEffect(() => {
    if (state !== "required") return;
    const prev = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => { document.body.style.overflow = prev; };
  }, [state]);

  if (state === "required") return <OnboardingWizard />;
  if (error && state === "skip") {
    return null;
  }
  return null;
}