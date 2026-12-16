/**
 * Shared global state across Portal LION CMS modules.
 */
export const state = {
  currentUser: null,
  currentEditingBookId: null,
  currentEditingDigitalId: null,
  currentBookingStatus: 'all',
  currentBookCategory: 'all',
  cachedBookings: [],
  cachedVisits: [],
  cachedBooks: [],
  cachedDigitals: [],
  selectedBookingForReminder: null,
};

