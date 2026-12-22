use std::fmt::{Debug, Display};

// 多重约束写在尖括号里，约束一多，签名开始变得拥挤
fn describe_pair<T: Display + Clone, U: Debug + Clone>(a: T, b: U) -> String {
    format!(
        "a={}, b={:?}（各自的克隆：{}, {:?}）",
        a,
        b,
        a.clone(),
        b.clone()
    )
}

// 用 where 子句重写，约束和参数列表分开，可读性更好，尤其是约束更复杂时
fn describe_pair_where<T, U>(a: T, b: U) -> String
where
    T: Display + Clone,
    U: Debug + Clone,
{
    format!(
        "a={}, b={:?}（各自的克隆：{}, {:?}）",
        a,
        b,
        a.clone(),
        b.clone()
    )
}

struct Repository<T> {
    items: Vec<T>,
}

impl<T> Repository<T> {
    fn new() -> Self {
        Repository { items: Vec::new() }
    }

    fn add(&mut self, item: T) {
        self.items.push(item);
    }
}

// 只有当 T 满足 PartialOrd 时，才提供这个关联函数——
// 这是"泛型约束应用在 impl 块上"的实战场景
impl<T: PartialOrd + Copy> Repository<T> {
    fn max(&self) -> Option<T> {
        if self.items.is_empty() {
            return None;
        }
        let mut max = self.items[0];
        for &item in &self.items {
            if item > max {
                max = item;
            }
        }
        Some(max)
    }
}

fn main() {
    let result1 = describe_pair(42, "hello");
    println!("{}", result1);

    let result2 = describe_pair_where(3.14, vec![1, 2, 3]);
    println!("{}", result2);

    let mut repo = Repository::new();
    repo.add(30);
    repo.add(90);
    repo.add(50);
    println!("最大值：{:?}", repo.max());
}
