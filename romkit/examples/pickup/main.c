#include "player.h"
#include "sms_assets.h"

__sfr __at (0xbe) video_data;
__sfr __at (0xbf) video_control;
__sfr __at (0x3f) controller_control;
__sfr __at (0xdc) controller_one;

#define NAME_TABLE_WRITE 0x7800
#define GEM_ROW 11
#define GEM_LEFT 12
#define GEM_RIGHT 19
#define BUTTON_ONE 0x10

static const unsigned char silent_effect[] = {0};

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

static void set_gem_cell(unsigned char column, unsigned char tile)
{
    video_address(NAME_TABLE_WRITE + (GEM_ROW * 32 + column) * 2);
    video_data = tile;
    video_data = 0;
}

static void setup_display(void)
{
    unsigned int cell;
    unsigned char index;

    video_register(1, 0x00);
    video_register(0, 0x04);
    video_register(2, 0x0e);
    video_register(5, 0x7e);
    video_register(7, 0x00);
    video_register(8, 0x00);
    video_register(9, 0x00);

    video_address(0xc000);
    for (index = 0; index < sizeof(colors); ++index) {
        video_data = colors[index];
    }

    /* Tile 0 is the background. Tile 1 uses the first exported pattern. */
    video_address(0x4000);
    for (index = 0; index < 32; ++index) {
        video_data = 0;
    }
    for (index = 0; index < 32; ++index) {
        video_data = patterns[index];
    }

    video_address(NAME_TABLE_WRITE);
    for (cell = 0; cell < 32 * 24; ++cell) {
        video_data = 0;
        video_data = 0;
    }
    video_address(0x7f00);
    video_data = 0xd0;

    set_gem_cell(GEM_LEFT, 1);
    video_register(1, 0x40);
}

void main(void)
{
    unsigned char column = GEM_LEFT;
    unsigned char was_pressed = 0;
    unsigned char pressed;

    controller_control = 0xff;
    psg_start(silent_effect);
    setup_display();
    for (;;) {
        if ((video_control & 0x80) == 0) {
            continue;
        }
        pressed = (controller_one & BUTTON_ONE) == 0;
        if (pressed && !was_pressed) {
            set_gem_cell(column, 0);
            column = (column == GEM_LEFT) ? GEM_RIGHT : GEM_LEFT;
            set_gem_cell(column, 1);
            psg_start(effect);
        }
        was_pressed = pressed;
        psg_frame();
    }
}
