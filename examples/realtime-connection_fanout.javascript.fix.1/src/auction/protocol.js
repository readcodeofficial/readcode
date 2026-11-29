let sequence = 0;

export function encode(message) {
  sequence += 1;
  return JSON.stringify({ seq: sequence, ...message });
}

export function decode(raw) {
  let value;
  try {
    value = JSON.parse(raw);
  } catch {
    return { error: "malformed json" };
  }
  if (value === null || typeof value !== "object" || typeof value.type !== "string") {
    return { error: "message needs a type" };
  }
  return { message: value };
}

export const lotRoom = (lotId) => `lot:${lotId}`;
