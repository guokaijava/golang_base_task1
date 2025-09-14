package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func main() {

	// 1. 只出现一次的数字
	//nums := [3]int{2, 2, 1}
	//nums := [5]int{4,1,2,1,2}
	//nums := [1]int{1}
	//fmt.Println("只出现一次的数字是=", Test1(nums[:]))
	// 2. 判断一个整数是否是回文数 (数字操作、条件判断)
	//fmt.Println("是否是回文数=", Test2(121))
	// 3. 给定一个只包括 '('，')'，'{'，'}'，'['，']' 的字符串，判断字符串是否有效
	//fmt.Println("字符串是否有效=", Test3("([{}])"))
	// 4. 查找字符串数组中的最长公共前缀
	//fmt.Println("最长公共前缀是=", Test4([]string{"flower", "flow", "flight"}))
	// 5. 给定一个由整数组成的非空数组所表示的非负整数，在该数的基础上加一
	//fmt.Println("加一=", Test5([]int{1, 2, 3, 8}))
	// 6. 删除有序数组中的重复项
	//nums := []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}
	//lens, arr := Test6(nums)
	//fmt.Println("删除重复项的数组=", lens, arr)
	// 7. 合并区间
	//nums := [][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}
	//fmt.Println("合并后的区间=", Test7(nums))
	// 8. 给定一个整数数组 nums 和一个目标值 target，请你在该数组中找出和为目标值的那两个整数
	nums := []int{1, 2, 3}
	fmt.Println("那两个整数是=", Test8(nums, 5))
}

func Test8(nums []int, target int) []int {
	numMap := make(map[int]int)
	for i, num := range nums {
		complement := target - num
		if j, ok := numMap[complement]; ok {
			return []int{j, i}
		}
		numMap[num] = i
	}
	return nil
}

func Test7(intervals [][]int) [][]int {
	if len(intervals) <= 1 {
		return intervals
	}
	// 排序 按照区间开始的位置排序
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})
	merged := [][]int{intervals[0]}
	for i := 1; i < len(intervals); i++ {
		last := merged[len(merged)-1]
		current := intervals[i]
		if current[0] <= last[1] { // 有重叠的部分 更新最大区间
			if current[1] > last[1] {
				last[1] = current[1]
			}
		} else {
			merged = append(merged, current)
		}
	}
	return merged
}

func Test6(nums []int) (int, []int) {
	i := 0
	for j := 1; j < len(nums); j++ {
		if nums[j] != nums[i] {
			i++
			nums[i] = nums[j]
		}
	}
	return i + 1, nums[:i+1]
}

// Test5 数组操作、进位处理
func Test5(digits []int) []int {
	n := len(digits)
	for i := n - 1; i >= 0; i-- {
		if digits[i] < 9 {
			digits[i]++
			return digits
		}
		digits[i] = 0
	}
	return append([]int{1}, digits...)
}

// Test4 考察strings.HasPrefix 用死循环一段一段比较
func Test4(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	prefix := strs[0]
	for i := 1; i < len(strs); i++ {
		for !strings.HasPrefix(strs[i], prefix) {
			prefix = prefix[:len(prefix)-1]
			if prefix == "" {
				return ""
			}
		}
	}
	return prefix
}

// Test3 有效的括号
func Test3(s string) bool {
	stack := make([]rune, 0)
	mapping := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}
	for _, char := range s {
		if closing, exists := mapping[char]; exists { // 有结束括号才做判断，否则都是左括号直接压入切片
			fmt.Print(stack)
			if len(stack) == 0 || stack[len(stack)-1] != closing { // 且结束括号在第一个or结束括号的左侧不是开始括号
				return false
			}
			stack = stack[:len(stack)-1] //碰到正常结束的 去掉一个左括号
		} else {
			stack = append(stack, char)
		}
	}
	fmt.Println(stack)
	return len(stack) == 0
}

// Test2 回文数是指正序（从左向右）和倒序（从右向左）读都是一样的整数
func Test2(x int) bool {
	if x < 0 {
		return false
	}
	flag := false
	// 数字转换为字符串 然后反转比较
	// 方法1:
	//s := strconv.Itoa(x)
	//for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
	//	if s[i] != s[j] {
	//		return false
	//	}
	//}
	//return true
	// 方法2:
	s := strconv.Itoa(x) //也可以使用strconv.FormatInt()
	s1 := func(s string) string {
		runes := []rune(s)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		return string(runes)
	}(s)
	if s == s1 {
		flag = true
	}
	return flag
}

// Test1 给定一个非空整数数组，除了某个元素只出现一次以外，其余每个元素均出现两次。找出那个只出现了一次的元素。可以使用 for 循环遍历数组，结合 if 条件判断和 map 数据结构来解决，例如通过 map 记录每个元素出现的次数，然后再遍历 map 找到出现次数为1的元素。
func Test1(arr []int) int {
	m := make(map[int]int)
	for i := range arr {
		m[arr[i]] += 1
	}
	a := 0
	for k, v := range m {
		if v == 1 {
			a = k
		}
	}
	return a
}
