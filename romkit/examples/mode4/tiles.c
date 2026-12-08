#include "sms_assets.h"

__sfr __at (0xbe) video_data;
__sfr __at (0xbf) video_control;

static void video_register(unsigned char index, unsigned char value)
{
    video_control = value;
    video_control = 0x80 | index;
}

static void video_address(unsigned int address)
{
    video_control = (unsigned char) address;
    video_control = (unsigned char) (address >> 8);
}

void main(void)
{
    unsigned int cell;
    unsigned char byte_index;

    video_register(1, 0x00);
    video_register(0, 0x04);
    video_register(2, 0x0e);
    video_register(5, 0x7e);
    video_register(7, 0x00);
    video_register(8, 0x00);
    video_register(9, 0x00);

    video_address(0xc000);
    for (byte_index = 0; byte_index < sizeof(colors); ++byte_index) {
        video_data = colors[byte_index];
    }

    /* The demo repeats the first tile from the export. */
    video_address(0x4000);
    for (byte_index = 0; byte_index < 32; ++byte_index) {
        video_data = patterns[byte_index];
    }

    video_address(0x7800);
    for (cell = 0; cell < 32 * 24; ++cell) {
        video_data = 0;
        video_data = 0;
    }

    video_address(0x7f00);
    video_data = 0xd0;
    video_register(1, 0x40);
}
