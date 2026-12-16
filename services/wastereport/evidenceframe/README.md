# P1 evidence frame

At the proposed P1 input boundary, call `ReadObject(reader, maxBytes)` before schema decoding. Supply the byte budget for the entire frame, including whitespace. On success, pass the returned bytes to the schema decoder. On error, discard the frame. The helper accepts one UTF-8 JSON object with unique decoded keys in every object. Array elements and sibling objects have independent scopes.

This package has no runtime callers. Cross-area integration awaits #655 sign-off.
