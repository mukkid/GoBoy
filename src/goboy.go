package GoBoy

type GameBoy struct {
    mram [8 * 1024]uint8
    vram [8 * 1024]uint8
}

type Register struct {
    regs [6]uint16
}

func (r *Register) getA() uint8 {
    return uint8(r.regs[0] >> 8)
}

func (r *Register) setA(value uint8) {
    expanded := uint16(value)
    expanded = expanded << 8
    r.regs[0] &= 0x00ff
    r.regs[0] |= expanded
}

func (r *Register) getF() uint8 {
    return uint8(r.regs[0])
}

func (r *Register) setF(value uint8) {
    r.regs[0] &= 0xff00
    r.regs[0] |= uint16(value)
}

func (r *Register) getB() uint8 {
    return uint8(r.regs[1] >> 8)
}

func (r *Register) setB(value uint8) {
    expanded := uint16(value)
    expanded = expanded << 8
    r.regs[1] &= 0x00ff
    r.regs[1] |= expanded
}

func (r *Register) getC() uint8 {
    return uint8(r.regs[1])
}

func (r *Register) setC(value uint8) {
    r.regs[1] &= 0xff00
    r.regs[1] |= uint16(value)
}

func (r *Register) getD() uint8 {
    return uint8(r.regs[2] >> 8)
}

func (r *Register) setD(value uint8) {
    expanded := uint16(value)
    expanded = expanded << 8
    r.regs[2] &= 0x00ff
    r.regs[2] |= expanded
}

func (r *Register) getE() uint8 {
    return uint8(r.regs[2])
}

func (r *Register) setE(value uint8) {
    r.regs[2] &= 0xff00
    r.regs[2] |= uint16(value)
}

func (r *Register) getH() uint8 {
    return uint8(r.regs[3] >> 8)
}

func (r *Register) setH(value uint8) {
    expanded := uint16(value)
    expanded = expanded << 8
    r.regs[3] &= 0x00ff
    r.regs[3] |= expanded
}

func (r *Register) getL() uint8 {
    return uint8(r.regs[3])
}

func (r *Register) setL(value uint8) {
    r.regs[3] &= 0xff00
    r.regs[3] |= uint16(value)
}

func (r *Register) getSP() uint16 {
    return r.regs[4]
}

func (r *Register) setSP(value uint16) {
    r.regs[4] = value
}

func (r *Register) getPC() uint16 {
    return r.regs[5]
}

func (r *Register) setPC(value uint16) {
    r.regs[5] = value
}

func (r *Register) getAF() uint16 {
    return r.regs[0]
}

func (r *Register) setAF(value uint16) {
    r.regs[0] = value
}

func (r *Register) getBC() uint16 {
    return r.regs[1]
}

func (r *Register) setBC(value uint16) {
    r.regs[1] = value
}

func (r *Register) getDE() uint16 {
    return r.regs[2]
}

func (r *Register) setDE(value uint16) {
    r.regs[2] = value
}

func (r *Register) getHL() uint16 {
    return r.regs[3]
}

func (r *Register) setHL(value uint16) {
    r.regs[3] = value
}
