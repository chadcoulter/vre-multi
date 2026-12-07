use photonic_vre::{GateContext,phase4::Runtime};
#[test] fn offline_blocks() {
    assert_eq!(Runtime::default().turn(&GateContext::default(), "aaaa", "inspect").reason,"classifier_missing");
}
