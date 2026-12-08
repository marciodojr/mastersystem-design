#include "player.h"

__sfr __at (0x7f) psg_data;

static const unsigned char *next_record;
static unsigned char remaining;

static void mute(void)
{
    psg_data = 0x9f;
    psg_data = 0xbf;
    psg_data = 0xdf;
    psg_data = 0xff;
}

void psg_start(const unsigned char *effect)
{
    mute();
    psg_data = 0x80;
    psg_data = 0x00;
    psg_data = 0xa0;
    psg_data = 0x00;
    psg_data = 0xc0;
    psg_data = 0x00;
    psg_data = 0xe0;
    next_record = effect;
    remaining = 0;
}

void psg_frame(void)
{
    unsigned char writes;

    if (!next_record) {
        return;
    }
    if (remaining == 0) {
        remaining = *next_record++;
        if (remaining == 0) {
            mute();
            next_record = 0;
            return;
        }

        writes = *next_record++;
        while (writes != 0) {
            psg_data = *next_record++;
            --writes;
        }
    }
    --remaining;
}
