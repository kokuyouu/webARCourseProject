const local = ["localhost", "127.0.0.1"].includes(location.hostname);
export const apiBase = local
  ? location.protocol + "//" + location.hostname + ":8080/api/v1"
  : "https://electric-non-concentration-listings.trycloudflare.com/api/v1";
