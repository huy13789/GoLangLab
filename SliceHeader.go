type SliceHeader struct {
	Data uintptr // 1. Con trỏ (Pointer) trỏ tới phần tử đầu tiên trong mảng gốc
	Len  int     // 2. Độ dài (Số phần tử hiện tại)
	Cap  int     // 3. Sức chứa (Số phần tử tối đa từ vị trí con trỏ)
}

type slice struct {
	array unsafe.Pointer // <-- ĐÂY CHÍNH LÀ CON TRỎ!
	len   int
	cap   int
}