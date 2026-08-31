import { consumeSignInNotice, setSignInNotice } from './signInNotice';

describe('signInNotice', () => {
  it('returns the set notice on first consume and clears it', () => {
    setSignInNotice('Session expired. Please sign in again.');
    expect(consumeSignInNotice()).toBe('Session expired. Please sign in again.');
    expect(consumeSignInNotice()).toBeNull();
  });

  it('returns null when no notice has been set', () => {
    expect(consumeSignInNotice()).toBeNull();
  });
});
