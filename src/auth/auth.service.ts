import * as crypto from 'crypto';
import {
  ConflictException,
  Injectable,
  NotFoundException,
  UnauthorizedException,
  UnprocessableEntityException,
} from '@nestjs/common';
import { PrismaService } from 'src/prisma/prisma.service';
import { SignUpDTO } from './dto/sign-up.dto';
import * as argon2 from 'argon2';
import { NodemailerService } from 'src/nodemailer/nodemailer.service';
import { ConfigService } from '@nestjs/config';
import { SignInDTO } from './dto/sign-in.dto';
import { JwtService, TokenExpiredError } from '@nestjs/jwt';
import { Profile } from 'passport-google-oauth20';
import { User } from 'generated/prisma';
import { RedisService } from 'src/redis/redis.service';
import { VerifyEmailDTO } from './dto/verify-email.dto';

@Injectable()
export class AuthService {
  constructor(
    private readonly prisma: PrismaService,
    private readonly mail: NodemailerService,
    private readonly config: ConfigService,
    private readonly jwt: JwtService,
    private readonly redis: RedisService,
  ) {}

  async googleSignIn(user: User) {
    const accessToken = await this.jwt.signAsync(
      { id: user.id },
      { secret: this.config.get('JWT_SECRET'), expiresIn: '1h' },
    );

    if (!user.refresh_token) {
      const refreshToken = await this.signRefreshToken(user.id);
      return {
        data: {
          user: { id: user.id, email: user.email, name: user.name },
          jwt: {
            accessToken,
            refreshToken,
          },
        },
      };
    }

    try {
      const jwt = await this.jwt.verifyAsync(user.refresh_token, {
        secret: this.config.get('JWT_SECRET'),
      });

      return {
        data: {
          user: { id: user.id, email: user.email, name: user.name },
          jwt: {
            accessToken,
            refreshToken: user.refresh_token,
          },
        },
      };
    } catch (err) {
      if (err instanceof TokenExpiredError) {
        const refreshToken = await this.signRefreshToken(user.id);

        return {
          data: {
            user: { id: user.id, email: user.email, name: user.name },
            jwt: {
              accessToken,
              refreshToken,
            },
          },
        };
      }
    }
  }

  async googleValidation(profile: Profile) {
    const email = profile?.emails?.[0]?.value ?? profile._json?.email;
    const name = `user${profile.id}`;

    if (!email) {
      throw new UnprocessableEntityException(
        `Unable to process user${profile.id} google profile. Email is not set`,
      );
    }

    const user = await this.prisma.user.upsert({
      where: {
        email,
      },
      update: {},
      create: {
        name,
        email,
        isEmailVerified: true,
      },
      omit: {
        password: true,
        refresh_token: true,
      },
    });

    return user;
  }

  async signIn(dto: SignInDTO) {
    const user = await this.prisma.user.findUnique({
      where: {
        email: dto.email,
      },
    });

    if (!user) {
      throw new UnauthorizedException('Invalid email and/or password');
    }

    if (!user.isEmailVerified) {
      const code = await this.redis.client.GET(
        `verification_code/${user.email}`,
      );
      if (code) {
        throw new UnauthorizedException('Email not verified');
      }

      this.sendEmailWithVerificationCode(user.email);

      throw new UnauthorizedException(
        'Verification code was expired and email was not verified. We have send you verification email again.',
      );
    }

    if (!user.password) {
      throw new UnauthorizedException(
        'Users password is not set. Maybe, try to sign in with Google/Apple?',
      );
    }

    const match = await argon2.verify(user.password, dto.password);
    if (!match) {
      throw new UnauthorizedException('Invalid email and/or password');
    }

    const accessToken = await this.jwt.signAsync(
      { id: user.id },
      { secret: this.config.get('JWT_SECRET'), expiresIn: '1h' },
    );

    if (!user.refresh_token) {
      const refreshToken = await this.signRefreshToken(user.id);
      return {
        data: {
          user: { id: user.id, email: user.email, name: user.name },
          jwt: {
            accessToken,
            refreshToken,
          },
        },
      };
    }

    try {
      const jwt = await this.jwt.verifyAsync(user.refresh_token, {
        secret: this.config.get('JWT_SECRET'),
      });

      return {
        data: {
          user: { id: user.id, email: user.email, name: user.name },
          jwt: {
            accessToken,
            refreshToken: user.refresh_token,
          },
        },
      };
    } catch (err) {
      if (err instanceof TokenExpiredError) {
        const refreshToken = await this.signRefreshToken(user.id);

        return {
          data: {
            user: { id: user.id, email: user.email, name: user.name },
            jwt: {
              accessToken,
              refreshToken,
            },
          },
        };
      }
    }
  }

  async signUp(dto: SignUpDTO) {
    const userWithEmailExists = await this.prisma.user.findUnique({
      where: {
        email: dto.email,
      },
    });

    if (userWithEmailExists) {
      throw new ConflictException('User with such email already exists');
    }

    const hash = await argon2.hash(dto.password, { type: argon2.argon2id });

    const environment = this.config.get('NODE_ENV');

    const user = await this.prisma.user.create({
      data: {
        name: dto.name,
        email: dto.email,
        password: hash,
        isEmailVerified: environment === 'prod' ? false : true,
      },
      omit: {
        password: true,
        refresh_token: true,
      },
    });

    if (environment === 'prod') {
      this.sendEmailWithVerificationCode(dto.email);
    }

    return {
      data: user,
    };
  }

  async refresh(userId: string) {
    const user = await this.prisma.user.findUnique({
      where: {
        id: userId,
      },
    });

    if (!user) {
      throw new NotFoundException('User not found');
    }

    if (!user.refresh_token) {
      throw new ConflictException(
        'Refresh token is missing. Sign in to create a new refresh token',
      );
    }

    try {
      const jwt = await this.jwt.verifyAsync(user.refresh_token, {
        secret: this.config.get('JWT_SECRET'),
      });

      const accessToken = await this.jwt.signAsync(
        { id: user.id },
        { secret: this.config.get('JWT_SECRET'), expiresIn: '1h' },
      );

      return {
        data: {
          accessToken,
        },
      };
    } catch (err) {
      if (err instanceof TokenExpiredError) {
        throw new UnauthorizedException(
          'Refresh token expired. Sign in to create a new refresh token',
        );
      }
    }
  }

  async verifyEmail(dto: VerifyEmailDTO) {
    const user = await this.prisma.user.findUnique({
      where: {
        email: dto.email,
      },
    });

    if (!user) {
      throw new NotFoundException('User with such email not found');
    }

    const code = await this.redis.client.GET(`verification_code/${dto.email}`);

    if (!code) {
      throw new ConflictException('Verification code expired');
    }

    if (code !== dto.code) {
      throw new ConflictException(`Invalid verification code`);
    }

    const updatedUser = await this.prisma.user.update({
      where: {
        email: dto.email,
      },
      data: {
        isEmailVerified: true,
      },
      omit: {
        password: true,
        refresh_token: true,
      },
    });

    return {
      data: updatedUser,
    };
  }

  private async signRefreshToken(userId: string) {
    const refreshToken = await this.jwt.signAsync(
      { id: userId },
      { secret: this.config.get('JWT_SECRET'), expiresIn: '7d' },
    );

    const updatedUser = await this.prisma.user.update({
      where: {
        id: userId,
      },
      data: {
        refresh_token: refreshToken,
      },
    });

    return refreshToken;
  }

  private async sendEmailWithVerificationCode(to: string) {
    try {
      const code = crypto.randomBytes(32).toString('base64url');
      const verificationURL = `${this.config.get('FRONTEND_URL')}/auth/verify-email?email=${to}&code=${code}`;

      await this.redis.client.SETEX(`verification_code/${to}`, 3600, code);

      return this.mail.send({
        from: this.config.get('SMTP_USER'),
        to,
        subject: 'Recommind - Email Verification',
        html: `
      Welcome to Recommind! Verify your email by clicking the button below!
      <a href=${verificationURL}>Verify Email<a> 
      `,
      });
    } catch (err) {
      console.error(err);
    }
  }
}
