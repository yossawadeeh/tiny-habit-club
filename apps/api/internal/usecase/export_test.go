package usecase

// WaitForStorageCleanup blocks until the photo deletions DeleteClub started
// in the background have finished.
func WaitForStorageCleanup(uc MembershipUsecase) { uc.(*membershipUsecase).cleanup.Wait() }
