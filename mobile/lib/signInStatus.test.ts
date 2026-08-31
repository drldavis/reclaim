import { describeSignInStatus } from './signInStatus';

describe('describeSignInStatus', () => {
  it('maps needs_second_factor', () => {
    const result = describeSignInStatus('needs_second_factor');
    expect(result).toContain('Two-factor');
    expect(result).not.toContain('needs_second_factor');
  });

  it('maps needs_new_password', () => {
    const result = describeSignInStatus('needs_new_password');
    expect(result).toContain('password must be reset');
    expect(result).not.toContain('needs_new_password');
  });

  it('maps needs_first_factor', () => {
    const result = describeSignInStatus('needs_first_factor');
    expect(result).toContain('Additional verification');
    expect(result).not.toContain('needs_first_factor');
  });

  it('maps an unknown status to the generic message', () => {
    const result = describeSignInStatus('some_unknown_status');
    expect(result).toContain('Could not complete sign-in');
    expect(result).not.toContain('some_unknown_status');
  });
});
