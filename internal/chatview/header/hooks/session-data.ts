// Stand-in for type checks and `claude plugin test`. jedkx-cli writes the real
// file next to the hooks when it starts Claude (internal/chatview, sessionData);
// it is not embedded, so this copy never ships.
export default {
  motion: true,
  animation: "shimmer",
  noxColor: "#e8e8eb",
  accent: "#e64336",
  highlight: "#8abaff",
  success: "#68e49a",
  warning: "#ffd070",
  error: "#ff768b",
  dim: "#5e5e5e",
  text: "#f5f5f5",
};
