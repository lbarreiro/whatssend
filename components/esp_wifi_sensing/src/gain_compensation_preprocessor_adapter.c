#include "gain_compensation_preprocessor_adapter.h"

#include "../third_party/esp_csi/gain_ctrl/esp_csi_gain_ctrl.h"

esp_err_t gain_compensation_preprocessor_record_rx_gain(uint8_t agc_gain, int8_t fft_gain)
{
    return esp_csi_gain_ctrl_record_rx_gain(agc_gain, fft_gain);
}

esp_err_t gain_compensation_preprocessor_get_rx_gain_baseline(uint8_t *agc_gain, int8_t *fft_gain)
{
    return esp_csi_gain_ctrl_get_rx_gain_baseline(agc_gain, fft_gain);
}

void gain_compensation_preprocessor_reset_rx_gain_baseline(void)
{
    esp_csi_gain_ctrl_reset_rx_gain_baseline();
}

esp_err_t gain_compensation_preprocessor_apply(void *data,
                                                uint16_t size,
                                                bool samples_are_16bit,
                                                uint8_t agc_gain,
                                                int8_t fft_gain,
                                                gain_compensation_preprocessor_result_t *result)
{
    float compensation_gain = 0.0f;
    esp_err_t err = esp_csi_gain_ctrl_compensate_rx_gain(data,
                                                         size,
                                                         samples_are_16bit,
                                                         &compensation_gain,
                                                         agc_gain,
                                                         fft_gain);
    if (err != ESP_OK) {
        return err;
    }

    if (result != NULL) {
        result->compensation_gain = compensation_gain;
        result->agc_gain = agc_gain;
        result->fft_gain = fft_gain;
    }

    return ESP_OK;
}
