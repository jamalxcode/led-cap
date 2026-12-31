package main

/*
void setStayAwake(int on);
*/
import "C"

// stayAwake keeps the Mac from sleeping, and from slowing this app down in the
// background, while a playlist or countdown is running.
func stayAwake(on bool) {
	v := C.int(0)
	if on {
		v = 1
	}
	C.setStayAwake(v)
}
