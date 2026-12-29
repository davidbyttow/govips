#include "encode.h"
#include "fpng.h"

#include <memory>

using Buffer = std::vector<uint8_t>;

GovipsPng govips_fpng_encode(const void *pixels, int w, int h, int bands) {
  try {
    std::unique_ptr<Buffer> out(new Buffer);
    if (!fpng::fpng_encode_image_to_memory(pixels, w, h, bands, *out))
      return {};
    GovipsPng result{out.get(), out->data(), out->size()};
    out.release();
    return result;
  } catch (...) {
    // Allocation failures must not unwind through cgo.
    return {};
  }
}

void govips_fpng_free(void *owner) { delete static_cast<Buffer *>(owner); }
