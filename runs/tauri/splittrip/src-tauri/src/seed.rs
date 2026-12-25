use crate::models::{Category, Expense, Participant, SplitMode, Theme, TripData};
use std::collections::BTreeMap;

pub fn seeded_trip() -> TripData {
    let all = vec![
        "p1".to_string(),
        "p2".to_string(),
        "p3".to_string(),
        "p4".to_string(),
    ];

    let mut snack_shares = BTreeMap::new();
    snack_shares.insert("p1".to_string(), 1_800);
    snack_shares.insert("p2".to_string(), 2_200);
    snack_shares.insert("p3".to_string(), 1_600);
    snack_shares.insert("p4".to_string(), 1_600);

    TripData {
        trip_name: "Kyoto Weekend".to_string(),
        currency: "JPY".to_string(),
        theme: Theme::Light,
        next_id: 7,
        participants: vec![
            Participant {
                id: "p1".to_string(),
                name: "Ken".to_string(),
            },
            Participant {
                id: "p2".to_string(),
                name: "Yuki".to_string(),
            },
            Participant {
                id: "p3".to_string(),
                name: "Maya".to_string(),
            },
            Participant {
                id: "p4".to_string(),
                name: "Alex".to_string(),
            },
        ],
        expenses: vec![
            Expense {
                id: "e1".to_string(),
                description: "Ryokan Stay in Gion".to_string(),
                amount: 48_000,
                category: Category::Lodging,
                payer_id: "p1".to_string(),
                split: SplitMode::Equal {
                    participants: all.clone(),
                },
                created_at: "Fri · Day 1".to_string(),
            },
            Expense {
                id: "e2".to_string(),
                description: "Shinkansen Round-Trip Seats".to_string(),
                amount: 56_000,
                category: Category::Transit,
                payer_id: "p2".to_string(),
                split: SplitMode::Equal {
                    participants: all.clone(),
                },
                created_at: "Fri · Day 1".to_string(),
            },
            Expense {
                id: "e3".to_string(),
                description: "Kaiseki Dinner at Pontocho".to_string(),
                amount: 26_400,
                category: Category::Food,
                payer_id: "p1".to_string(),
                split: SplitMode::Equal {
                    participants: all.clone(),
                },
                created_at: "Fri · Day 1".to_string(),
            },
            Expense {
                id: "e4".to_string(),
                description: "Kiyomizu-dera & Arashiyama Tickets".to_string(),
                amount: 4_800,
                category: Category::Tickets,
                payer_id: "p3".to_string(),
                split: SplitMode::Equal { participants: all },
                created_at: "Sat · Day 2".to_string(),
            },
            Expense {
                id: "e5".to_string(),
                description: "Uji Matcha & Nishiki Market Snacks".to_string(),
                amount: 7_200,
                category: Category::Food,
                payer_id: "p3".to_string(),
                split: SplitMode::Custom {
                    shares: snack_shares,
                },
                created_at: "Sat · Day 2".to_string(),
            },
            Expense {
                id: "e6".to_string(),
                description: "Gion Taxi & Kyoto Bus Passes".to_string(),
                amount: 6_600,
                category: Category::Transit,
                payer_id: "p4".to_string(),
                split: SplitMode::Equal {
                    participants: vec!["p1".to_string(), "p2".to_string(), "p4".to_string()],
                },
                created_at: "Sun · Day 3".to_string(),
            },
        ],
    }
}
