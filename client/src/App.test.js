import { render, screen } from '@testing-library/react';
import App from './App';

test('renders username input screen', () => {
  render(<App />);
  const linkElement = screen.getByText(/Enter Your Username/i);
  expect(linkElement).toBeInTheDocument();
});