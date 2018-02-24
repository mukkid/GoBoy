package GoBoy

type GameBoy struct {
    mram [8 * 1024]uint8
    vram [8 * 1024]uint8
}

type Register struct {
    regs [6]uint16
}

func (r *Register) GetA() uint8 {
    return uint8(r.regs[0] >> 8)
}

func (r *Register) GetF() uint8 {
    return uint8(r.regs[0])
}

func (r *Register) GetB() uint8 {
    return uint8(r.regs[1] >> 8)
}

func (r *Register) GetC() uint8 {
    return uint8(r.regs[1])
}

func (r *Register) GetD() uint8 {
    return uint8(r.regs[2] >> 8)
}

func (r *Register) GetE() uint8 {
    return uint8(r.regs[2])
}

func (r *Register) getH() uint8 {
    return uint8(r.regs[3] >> 8)
}

func (r *Register) getL() uint8 {
    return uint8(r.regs[3])
}

func (r *Register) getSP() uint16 {
    return r.regs[4]
}

func (r *Register) getPC() uint16 {
    return r.regs[5]
}

func (r *Register) GetAF() uint16 {
    return r.regs[0]
}

func (r *Register) GetBC() uint16 {
    return r.regs[1]
}

func (r *Register) GetDE() uint16 {
    return r.regs[2]
}

func (r *Register) GetHL() uint16 {
    return r.regs[3]
}
