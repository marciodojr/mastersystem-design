#ifndef SMS_PSG_PLAYER_H
#define SMS_PSG_PLAYER_H

/* Start a stream produced by the sound editor. Call psg_frame once per VBlank. */
void psg_start(const unsigned char *effect);
void psg_frame(void);

#endif
