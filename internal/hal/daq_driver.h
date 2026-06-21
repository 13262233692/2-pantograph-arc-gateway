#ifndef DAQ_DRIVER_H
#define DAQ_DRIVER_H

#include <stdint.h>
#include <stddef.h>

#ifdef __cplusplus
extern "C" {
#endif

#define DAQ_SUCCESS            0
#define DAQ_ERR_NOT_INITIALIZED  -1
#define DAQ_ERR_BUFFER_FULL     -2
#define DAQ_ERR_HARDWARE        -3
#define DAQ_ERR_TIMEOUT         -4

typedef struct {
    int device_id;
    int sample_rate;
    int channel;
    double gain;
    int buffer_size;
} daq_config_t;

typedef struct {
    uint16_t header;
    uint64_t timestamp;
    float arc_energy;
    float accel_x;
    float accel_y;
    float accel_z;
    uint32_t sample_count;
    uint16_t status;
    uint16_t tail;
} daq_frame_t;

int daq_init(daq_config_t* config);
int daq_start(void);
int daq_stop(void);
int daq_close(void);
int daq_read_frame(daq_frame_t* frame, int timeout_ms);
int daq_get_buffer_usage(void);
int daq_is_running(void);

#ifdef __cplusplus
}
#endif

#endif
