#ifndef CG_ML_STILL_H
#define CG_ML_STILL_H

#include <stdint.h>

/* One camera the painter asked for. pitch is degrees.
   focus_y is where the center draws, 0 at the top and 1 at the bottom.
   style is an OSM Scout Mapbox style id, such as osmbright. */
typedef struct cg_ml_job {
	double lat, lon, zoom, bearing, pitch, focus_y;
	int w, h;
	char style[48];
} cg_ml_job;

/* 0: a still is ready. *w and *h are its size. When dst is not null and
      dst_n covers w*h*4, the still is copied into dst. A null dst only
      reports the size. The caller does not free anything.
   1: style or tiles are still loading, or dst is too small.
   2: EGL or the library cannot draw. */
int cg_ml_render(const cg_ml_job *job, uint8_t *dst, int dst_n, int *w, int *h);
/* Zoom of the pixels last returned. Lower than the request when Scout
   had no tiles at the asked zoom. */
double cg_ml_drawn_zoom(void);
void cg_ml_pause(void);

/* Projects n points through the camera of the last still. 0 on success. */
int cg_ml_project(const double *lat, const double *lon, int n, double *x, double *y);

void cg_ml_debug(int on);

#endif
