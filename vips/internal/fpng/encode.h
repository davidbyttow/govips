#pragma once

#include <stddef.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef struct {
  void *owner;
  void *data;
  size_t size;
} GovipsPng;

GovipsPng govips_fpng_encode(const void *pixels, int w, int h, int bands);
void govips_fpng_free(void *owner);

#ifdef __cplusplus
}
#endif
