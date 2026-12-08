#include "player.h"
#include "sms_assets.h"

__sfr __at (0xbf) video_control;

void main(void)
{
    video_control = 0x04;
    video_control = 0x80;
    psg_start(effect);

    /* Reading status acknowledges VBlank. The starter leaves IRQs disabled. */
    for (;;) {
        if (video_control & 0x80) {
            psg_frame();
        }
    }
}
