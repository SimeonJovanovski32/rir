// Accounts and doctors from the development seed
// (resources/config/cybermedico/compose.sql). Local and CI only.
export const PASSWORD = 'cybermedico-dev';

export const ADMIN = { email: 'admin@cybermedico.com' };

export const DOCTORS = {
  carter: {
    id: '22222222-2222-2222-2222-222222222221',
    email: 'dr.carter@cybermedico.com',
    name: 'Dr. Emily Carter',
    specialization: 'Cardiology',
  },
  wilson: {
    id: '22222222-2222-2222-2222-222222222222',
    email: 'dr.wilson@cybermedico.com',
    name: 'Dr. James Wilson',
    specialization: 'Neurology',
  },
  mitchell: {
    id: '22222222-2222-2222-2222-222222222223',
    email: 'dr.mitchell@cybermedico.com',
    name: 'Dr. Sarah Mitchell',
    specialization: 'Endocrinology',
  },
  bennett: {
    id: '22222222-2222-2222-2222-222222222224',
    email: 'dr.bennett@cybermedico.com',
    name: 'Dr. Michael Bennett',
    specialization: 'Orthopedics',
  },
} as const;

export type Doctor = (typeof DOCTORS)[keyof typeof DOCTORS];
