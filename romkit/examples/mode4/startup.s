        .module startup
        .globl _main
        .globl s__DATA, l__DATA
        .globl s__INITIALIZED, s__INITIALIZER, l__INITIALIZER

        .area _VECTORS (ABS)
        .org 0x0000
        di
        jp boot

        .org 0x0038
        reti

        .org 0x0066
        retn

        .area _CODE
boot:
        ld sp, #0xdf00
        im 1

        ld hl, #s__DATA
        ld bc, #l__DATA
clear_data:
        ld a, b
        or c
        jr z, copy_data
        ld (hl), #0
        inc hl
        dec bc
        jr clear_data

copy_data:
        ld bc, #l__INITIALIZER
        ld a, b
        or c
        jr z, run_main
        ld hl, #s__INITIALIZER
        ld de, #s__INITIALIZED
        ldir

run_main:
        call _main
idle:
        halt
        jr idle

        .area _INITIALIZER
        .area _DATA
        .area _INITIALIZED
