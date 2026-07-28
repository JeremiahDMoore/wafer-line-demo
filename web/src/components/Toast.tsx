interface ToastProps {
  message: string;
  tone: "success" | "error";
  onClose: () => void;
}

export function Toast({ message, tone, onClose }: ToastProps) {
  return (
    <button className={`toast toast-${tone}`} onClick={onClose}>
      <span>{tone === "success" ? "✓" : "!"}</span>
      <strong>{message}</strong>
      <small>Dismiss</small>
    </button>
  );
}
