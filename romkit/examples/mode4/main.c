__sfr __at (0xbe) video_data;
__sfr __at (0xbf) video_control;
__sfr __at (0x7f) psg;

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
    unsigned char row;

    psg = 0x9f;
    psg = 0xbf;
    psg = 0xdf;
    psg = 0xff;

    video_register(1, 0x00);
    video_register(0, 0x04);
    video_register(2, 0x0e);
    video_register(5, 0x7e);
    video_register(7, 0x00);
    video_register(8, 0x00);
    video_register(9, 0x00);

    /* Background palette entries 0 (black), 1 (red), and 2 (green). */
    video_address(0xc000);
    video_data = 0x00;
    video_data = 0x03;
    video_data = 0x0c;

    /* Tile zero has two four-pixel stripes. Alternate them by row. */
    video_address(0x4000);
    for (row = 0; row < 8; ++row) {
        video_data = (row & 1) ? 0x0f : 0xf0;
        video_data = (row & 1) ? 0xf0 : 0x0f;
        video_data = 0;
        video_data = 0;
    }

    video_address(0x7800);
    for (cell = 0; cell < 32 * 24; ++cell) {
        video_data = 0;
        video_data = 0;
    }

    /* In 192-line Mode 4, sprite Y = $D0 ends the sprite list. */
    video_address(0x7f00);
    video_data = 0xd0;
    video_register(1, 0x40);
}
