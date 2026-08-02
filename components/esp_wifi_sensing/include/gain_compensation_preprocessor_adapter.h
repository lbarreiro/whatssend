#pragma once

#include <stdbool.h>
#include <stdint.h>

#include "esp_err.h"

#ifdef __cplusplus
extern "C" {
#endif

typedef struct {
    float compensation_gain;
    uint8_t agc_gain;
    int8_t fft_gain;
} gain_compensation_preprocessor_result_t;

esp_err_t gain_compensation_preprocessor_record_rx_gain(uint8_t agc_gain, int8_t fft_gain);

esp_err_t gain_compensation_preprocessor_get_rx_gain_baseline(uint8_t *agc_gain, int8_t *fft_gain);

void gain_compensation_preprocessor_reset_rx_gain_baseline(void);

esp_err_t gain_compensation_preprocessor_apply(void *data,
                                                uint16_t size,
                                                bool samples_are_16bit,
                                                uint8_t agc_gain,
                                                int8_t fft_gain,
                                                gain_compensation_preprocessor_result_t *result);

#ifdef __cplusplus
}
#endif
