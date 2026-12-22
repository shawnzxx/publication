use std::fmt;

// 用 derive 自动生成 Debug、Clone、PartialEq
#[derive(Debug, Clone, PartialEq)]
struct Version {
    major: u32,
    minor: u32,
}

// 手写等价实现（仅用来对比 derive 到底帮我们生成了什么）
struct VersionManual {
    major: u32,
    minor: u32,
}

impl fmt::Debug for VersionManual {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        f.debug_struct("VersionManual")
            .field("major", &self.major)
            .field("minor", &self.minor)
            .finish()
    }
}

impl Clone for VersionManual {
    fn clone(&self) -> Self {
        VersionManual {
            major: self.major,
            minor: self.minor,
        }
    }
}

impl PartialEq for VersionManual {
    fn eq(&self, other: &Self) -> bool {
        self.major == other.major && self.minor == other.minor
    }
}

fn main() {
    let v1 = Version {
        major: 1,
        minor: 90,
    };
    let v2 = v1.clone();
    println!("derive 版本：{:?}", v1);
    println!("v1 == v2 ? {}", v1 == v2);

    let m1 = VersionManual {
        major: 1,
        minor: 90,
    };
    let m2 = m1.clone();
    println!("手写版本：{:?}", m1);
    println!("m1 == m2 ? {}", m1 == m2);
}
