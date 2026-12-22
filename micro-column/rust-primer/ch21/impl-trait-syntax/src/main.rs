use std::fmt::Display;

// 写法一：impl Trait 语法糖，简洁，适合简单场景
fn print_summary(item: &impl Display) {
    println!("摘要：{}", item);
}

// 写法二：完整的泛型 + trait bound 语法，和写法一完全等价
fn print_summary_generic<T: Display>(item: &T) {
    println!("摘要（泛型写法）：{}", item);
}

// 返回位置的 impl Trait：调用者不需要知道具体返回的是什么类型，
// 只需要知道它实现了 Display
fn make_greeting(name: &str) -> impl Display {
    format!("你好，{}！", name)
}

fn main() {
    print_summary(&42);
    print_summary(&"字符串切片");

    print_summary_generic(&3.14);

    let greeting = make_greeting("Tony");
    println!("{}", greeting);
}
