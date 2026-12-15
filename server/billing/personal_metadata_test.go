package billing

import "testing"

func TestSortPersonalTagsByUsage(t *testing.T) {
	items := []PersonalTag{
		{Name: "出差", TransactionCount: 3},
		{Name: "报销", TransactionCount: 5},
		{Name: "旅行", TransactionCount: 0},
		{Name: "聚餐", TransactionCount: 3},
		{Name: "宠物", TransactionCount: 5},
	}
	sortPersonalTagsByUsage(items)
	want := []string{"宠物", "报销", "出差", "聚餐", "旅行"}
	for i, name := range want {
		if items[i].Name != name {
			t.Fatalf("index %d = %q, want %q (full order: %#v)", i, items[i].Name, name, items)
		}
	}
}
