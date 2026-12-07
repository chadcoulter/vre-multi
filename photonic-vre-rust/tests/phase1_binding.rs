use photonic_vre::phase1::*;
#[test] fn binding_capture(){let v=|s:&str|ASTNode::Variable{name:s.into()};let q=ASTNode::Quantifier{quant_type:QuantifierType::Forall,var:"y".into(),body:Box::new(ASTNode::Function{name:"f".into(),args:vec![v("x"),v("y")]})}; assert_eq!(free_vars(&q),vec!["x"]); assert_eq!(free_vars(&substitute(&q,"x",&v("y"))),vec!["y"]);}
