# fpng

`fpng.cpp` and `fpng.h` are unmodified from [fpng 1.0.6](https://github.com/richgel999/fpng/tree/925796543b9d26b8edfcdcecd94c1dac280f29fc/src).
The Unlicense is included at the end of `fpng.cpp`.

Only the in-memory encoder is exposed. We use the portable implementation
so binaries do not require SSE4.1 or PCLMUL. In this revision, `fpng_init`
is a no-op with SSE disabled. Recheck the IHDR and buffer size limits in
`ValidSize` when updating the upstream files.
